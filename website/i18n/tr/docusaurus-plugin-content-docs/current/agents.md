# Kodlama ajanları ve test çalıştırmaları

Betikler, MCP istemcileri ve test çalıştırmaları üzerinden hataları inceleyin. [Dokümantasyon dizini](README.md).

[Hataları sorgulama](#query-failures) · [MCP kurulumu](#set-up-an-mcp-client) ·
[Test çalıştırmaları](#check-a-test-run) · [GitHub Action](#report-failures-on-pull-requests) ·
[Çalıştırmaları karşılaştırma](#compare-two-runs) · [Çevrimdışı paketler](evidence.md)

## Hataları sorgulama {#query-failures}

Yapılandırılmış yerel veritabanını `geko failures --json` ile sorgulayın:

```sh
geko failures --json --service orders --status 503 --limit 10
```

Yanıt `items` alanını, başka bir sayfa varsa `next_cursor` alanını içerir.
Sonraki sayfa için aynı filtreleri koruyarak bu değeri `--cursor` ile verin. Tüm filtreler için
`geko failures --help` çalıştırın.

## MCP istemcisi kurma {#set-up-an-mcp-client}

Proje dizininizde Geko'yu bir MCP istemcisine kaydedin:

```sh
geko mcp setup claude-code   # writes .mcp.json
geko mcp setup cursor        # writes .cursor/mcp.json
geko mcp setup vscode        # writes .vscode/mcp.json
```

Her komut ilgili dosyaya bir `geko` sunucusu ekler ve diğer sunucuları korur.
Yerelde istemci, `geko mcp` komutunu mutlak yoluyla başlatır. Kurulum,
yapılandırmayı geçerli dizinde `geko serve` ile aynı şekilde çözümler;
kendiliğinden bulunan `geko.yaml` ve göreli `db_path` de buna dahildir.
`GEKO_DB_PATH` ve bir yapılandırma dosyası okunmuşsa `GEKO_CONFIG` için mutlak
yolları yazar. Böylece başka bir dizinde başlatılan istemci de aynı veritabanını
okur. Yalnızca yollar yazılır; token değerleri asla yazılmaz. `--server https://geko.example.com` ile bunun yerine o sunucunun
`/mcp` uç noktasına bağlanır: Claude Code ve Cursor, kendilerini başlatan
ortamdan `GEKO_TOKEN` gönderir, VS Code ise token'ı bir kez sorar. Kurulum, yorum içeren
dosyaları yeniden yazmayı reddeder. Böyle bir dosyada `--print` ile eklenecek
kaydı dosyaya yazmadan görüntüleyin. Son hata kanıtları için `list_failures`,
span sürelerini ve ilişkilerini sayfalar halinde görmek için `get_trace`,
tekrarlayan hataları trace sayıları, alınma zamanları, isteklerin HTTP sonuçları
ve değerlendirme durumlarıyla görmek için `list_failure_groups` kullanın.
Son aracın `state` parametresi `open` (varsayılan; yeniden açılan grupları da
içerir), `resolved`, `muted` veya `all` olabilir.
MCP istemcinizden grupları özetlemesini ve her `evidence_path` değerini Geko
arayüzünüze göreli bir bağlantıyla kaynak göstermesini isteyin. İstemci, yapay zekâ özetini
kendi modeliyle üretir. Geko grup istatistiklerini yerelde hesaplar.

`compare_trace`, hatalı bir trace'i aynı giriş işlemi, servis, uygulama ve ortama
ait son başarılı istekle birlikte döndürür ve aralarındaki süre farkını gösterir. `compare_versions`,
iki `service.version` değeri arasında işlem başına hata oranlarını ve ortalama
süreleri karşılaştırır.

`investigate_group`, bir ajanın grubu açıklamak için ihtiyaç duyduğu bilgileri
tek çağrıda döndürür: sayıları ve notuyla birlikte grup, en fazla 100 span süresi
içeren en son trace, durum açıklaması, varsa yığın izi dahil istisna olayları ve
`code.*` konum bilgisiyle en fazla on kanıt span'i, aynı işleme ait son başarılı
istek ve süre farkı. Ayrıca grubun trace'lerini giriş ve kanıt `service.version`
değerlerine göre, ilk alınma zamanıyla sıralayarak gösterir. Böylece grubun ilk
görüldüğü sürüm ilk satırda, en yeni sürüm son satırda yer alır. 20'den fazla
sürüm çifti varsa en eski 10 ve en yeni 10 çifti listeler, `versions_truncated`
alanını ayarlar ve `version_count` alanında tüm çiftlerin sayısını verir.
`get_trace` gibi başka span öznitelikleri döndürmez. Örneğin
*"Geko'daki açık hata gruplarını incele ve en büyüğü için bir düzeltme öner"*
diye sorun; [demo veri kümesinde](https://github.com/YunusEmreAlps/geko/blob/master/README.md#quick-start)
ödeme zaman aşımı grubu `GatewayClient.authorize` ve web-frontend 5.13.0 sürümünü işaret eder.

Seçilen birincil kanıt, ilk zaman çizelgesi sayfasının dışında kalsa veya ondan
önce on hata bulunsa bile `evidence_spans` içinde daima ilk sıradadır.
Ek kanıt ayrıntıları atlanmışsa `evidence_has_more` true olur; bunları incelemek
için arayüzde `group.evidence_path` açın. Zaman çizelgesi sayfalaması bağımsızdır:
`representative_trace.next_cursor` değerini `get_trace` çağrısına verin.

Sunucuda Geko, aynı salt okunur araçları arayüz dinleyicisindeki `/mcp` üzerinde
Streamable HTTP üzerinden sunar. Ajana bir okuma token'ı verin:

```sh
claude mcp add --transport http geko https://geko.example.com/mcp \
  --header "Authorization: Bearer <read token>"
```

`geko failures --json --server https://geko.example.com`, `GEKO_TOKEN` içindeki
token ile yerel dosya yerine sunucunun API'sini sorgular. Token olmadan `/mcp`,
arayüzün geri kalanı gibi yalnızca loopback Host'a yapılan isteklere yanıt verir.

`GEKO_MCP_TRIAGE=true` ile `/mcp`, değerlendirme token'ı veya erişim token'ı kullanan
istemcilere ya da token yapılandırılmadığında herhangi bir yerel istemciye
`set_group_state` de sunar. Ajan böylece düzelttiği grubu, düzeltmeyi içeren
sürümle birlikte çözülmüş olarak işaretleyebilir. Grup, sorunu çözen kişi olarak
token adını gösterir ve [denetim günlüğü](server.md#audit-log) değişikliği kaydeder.
Okuma token'ları ve stdio üzerinden `geko mcp` bu araca erişemez.
Telemetri metni, servisin girdisini kontrol eden kişilerin yerleştirdiği
talimatlar içerebilir; bu nedenle bunu yalnızca gözetiminiz altındaki ajanlar
için etkinleştirin.

Yerelde `geko failures` ve `geko mcp`, mevcut SQLite veritabanını salt okunur
modda açar. İstisna mesajları ve işlem adları ölçümlenen servislerden geldiği
için MCP araç açıklamaları telemetri metnini güvenilmeyen veri olarak işaretler.
Geçersiz biçimdeki bir istek satırı JSON-RPC hatasıyla yanıtlanır; oturum devam
eder. Her iki komut da Geko çalışırken veya kapatıldıktan sonra veritabanını
okuyabilir. Geko'nun sakladığı kanıtlar MCP istemcisinin bağlamında görünebilir.
Veritabanı şeması eskiyse önce eşleşen `geko serve` sürümünü çalıştırarak
şemayı taşıyın.

## Test çalıştırmasını kontrol etme {#check-a-test-run}

`geko run`, dışa aktarıcı ortam değişkenlerini Geko'ya yönlendirerek bir komut
çalıştırır, ardından o çalıştırmanın kimliğiyle etiketlenmiş hataları listeler:

```sh
geko run -- go test ./...
geko run -- npm test
geko run --server https://geko.example.com -- go test ./...
```

Ortamda zaten ayarlanmamışlarsa `OTEL_EXPORTER_OTLP_ENDPOINT`, protokol ve
500 ms toplu gönderim gecikmesini ayarlar; metrik ve günlük dışa aktarıcılarını
kapatır. Her komut `OTEL_RESOURCE_ATTRIBUTES` içinde benzersiz bir `geko.run.id`
alır. SDK bu kaynak özniteliğini okumalı ve dışa aktarmalıdır. Geko, alt süreç
sonlandıktan sonra bu kimlikle trace'leri sorgulamadan önce iki saniyeye kadar bekler.
Geç gelen trace'leri de görmek için arayüz bağlantısını yenileyin. Kimliği
`list_failures` çağrısına `run_id` veya `geko failures --json` komutuna
`--run-id` olarak verin. Özet standart hataya yazılır; komutun çıkış kodu korunur.

Yerel mod, gerekirse Geko'yu başlatır; sorgular için ve varsayılan dışa aktarım
kimlik bilgisi olarak `GEKO_ACCESS_TOKEN` kullanır. `--server` ile `GEKO_TOKEN`
değişkenini bir okuma token'ına, `GEKO_INGEST_TOKEN` değişkenini uygulamanın dışa
aktarım token'ına ayarlayın. Mevcut OTLP uç noktası ve başlık ayarları önceliklidir.
Çalıştırma kimliklerini destekleyen sunucu sürümü kullanın. Komuttan önce zaten
çalışan süreçlerin dahil olabilmesi için çalıştırma kimliğini kendi ölçümleme
mekanizmaları üzerinden almaları gerekir.

## Pull request'lerde hataları raporlama {#report-failures-on-pull-requests}

Geko Action, `geko run` üzerinden test komutu çalıştırır, hatalı trace'leri iş
özetine yazar, pull request'e yorum olarak ekler ve her birini herkesin kendi
Geko'sunda **Traces → All traces → Restore a trace** altında açabileceği OTLP
JSON olarak ekler. Linux ve macOS çalıştırıcılarında çalışır.

```yaml
permissions:
  contents: read
  pull-requests: write
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: YunusEmreAlps/geko@v0.2.0
        with:
          run: go test ./...
```

Komutun OpenTelemetry SDK'sı, standart `OTEL_*` değişkenlerini okumalı ve
`OTEL_RESOURCE_ATTRIBUTES` içindeki `geko.run.id` değerini dışa aktarmalıdır.
İş, komutun çıkış durumunu korur. Aynı pull request'teki sonraki çalıştırmalar
yeni yorum eklemek yerine mevcut yorumu günceller; token'ın yorum ekleyemediği
fork kaynaklı pull request'lerde de iş özeti oluşturulur. Action dışında
`geko run --report DIR`, aynı `report.md` dosyasını, listelenen trace'lerin `limit`
değerini ve `failures` içindeki hata sayısını içeren `report.json` durum
bildirim dosyasını ve `traces/` altındaki trace'leri yazar. Her çalıştırma önce
aynı dizindeki önceki çalıştırmanın sayısını ve trace'lerini kaldırır. Bildirim
dosyası ancak çalıştırmaya göre filtrelenmiş sorgu ve istenen tüm trace çıktıları
toplandıktan sonra `telemetry_status: available` olarak yayımlanır. Bu durum raporun toplandığını
doğrular; SDK dışa aktarımının eksiksiz olduğunu göstermez. Kayıtlı hata kanıtı olmayan
başarılı sorgu `failures: 0` içerir; sorgu/indirme/rapor hatası
`telemetry_status: unavailable` ve `failures: null` içerir. Hata durumunda eski
sayı dosyaları kaldırılır.

Action, `telemetry-status` ve `failures` çıktılarını sunar. Kullanılamayan veya
geçersiz bildirim dosyası `failures: unknown`, iş özetinde uyarı ve hata sayısı
içeren PR yorumunun oluşturulmaması sonucunu doğurur. Alt süreç komutunun çıkış
kodunu korur. Rapor her telemetri değerini kod olarak alıntılar; böylece
istisna mesajına yerleştirilmiş bir kullanıcı etiketi, bağlantı veya görsel düz metin olarak kalır.

### İsteğe bağlı doğrulanmış paket (kaynak koddan derlenen sürümler) {#optional-verified-package-source-builds}

**Henüz yayımlanmamış özellik:** hem Action kaynak kodu hem de Geko sürümü kanıt
komutlarını desteklemelidir; v0.2.0 bu seçeneği desteklemez. Örneğin, kaynak koddan
derlenmiş `./bin/geko` dosyasının bulunduğu bir Geko deposunda:

```yaml
- uses: ./
  with:
    geko-binary: ./bin/geko
    run: go test ./...
    package-evidence: "true"
    comment: "false"
```

`package-evidence` varsayılan olarak `"false"` değerindedir; mevcut ham rapor
artifact'i yüklenir. `"true"` olduğunda Action, rapor toplandıktan sonra katı
maskelemeyle `evidence preview`, `pack` ve `inspect` komutlarını çalıştırır.
Yalnızca doğrulanmış paket `geko-evidence-<job>-<attempt>-<run-id>` adıyla yüklenir.
Geko sürümü uyumsuzsa, bir aşama başarısız olursa veya rapor alınamazsa ham
raporlar alternatif olarak yüklenmez. Her çağrıda yeni bir geçici dizin
kullanılır; test komutunun çıkış kodu korunur.

`package-status`, `not_requested`, `verified` veya `unavailable` olur.
`package-directory` yalnızca paket doğrulandığında yerel runner dizinini gösterir.
Doğrulama; paketin yerel bütünlüğünü kontrol eder, artifact'in başarıyla
yüklendiğini, telemetrinin eksiksiz olduğunu veya gizliliği garanti etmez.
Yükleme hataları, işin sonucunu değiştirmeyen bir adım hatası olarak görünür.
Katı mod, paketlenen trace'lerden istisna mesajlarını ve yığın izlerini kaldırır;
anlık görüntü meta verileri yine de hassas olabilir. Bu seçenek mevcut iş
özetini, isteğe bağlı PR yorumlarını veya test komutunun günlüklerini maskelemez.
Bunları ayrıca inceleyin ve [paketlerin gizlilik sınırlarını](evidence.md) gözetin.

## Çalıştırma kanıtlarını çevrimdışı paylaşma {#share-a-captured-run-offline}

Boyut ve içerik sınırları belirlenmiş çalıştırma raporlarını paylaşmak için `geko evidence preview`,
`pack` ve `inspect` kullanın. Komutlar, sınırlar, maskeleme, inceleme ve paket
karşılaştırması için [Çevrimdışı kanıt paketleri](evidence.md) sayfasına bakın.
Bu komutlar kaynak koddan derlenen sürüm gerektirir; v0.2.0 içinde bulunmazlar.

## İki çalıştırmayı karşılaştırma {#compare-two-runs}

**Henüz yayımlanmamış, kaynak kodda bulunan özellik:** Aşağıdaki komutlar ve
`baseline` Action girdisi yerel kaynak koddan derlenen sürümü gerektirir; v0.2.0 içinde
bulunmazlar. Yayımlanmış Action'ı `baseline` olmadan kullanmaya devam edin veya
yeni derlenmiş bir `geko-binary` sağlayın.

```sh
geko run --report before -- <your test command>
# Change the application code, then run the same workload.
geko run --baseline before/run.json --report after -- <your test command>
geko compare-runs --baseline before/run.json --candidate after/run.json --json
```

`run.json`, hata sayısını bildiren `report.json` dosyasından ayrı,
boyutu ve içeriği sınırlı bir karşılaştırma anlık görüntüsüdür. Trace/span sayılarını, giriş
servisi/ortamı/sürümü bağlamlarını ve en fazla 100 hata grubu ile 100 bağlamı
taşır. İstisna mesajları, yığın izleri veya grup notları içermez. Çalıştırma kimlikleri
sıfır olmayan, küçük harfli, 32 karakterlik onaltılık değerler olmalıdır. Anlık
görüntü dosyaları 2 MiB ile sınırlıdır ve kimlik/sayı/şema tutarlılıkları
doğrulanır; bu, dosya yazarının kimliğini doğrulamaz. İçe aktarılan raporları
güvenilmeyen telemetri olarak değerlendirin.

Paket dizinleri de kabul edilir. Paketin tamamına uygulanan bütünlük kontrolleri ve bağımsız
anlık görüntülerden farkı için [Çevrimdışı paketleri karşılaştırma](evidence.md#compare-packages)
bölümüne bakın.

Aynı çıktı dizini yeniden kullanılsa bile referans anlık görüntü, aday komut
başlamadan **önce** alınır. Bağımsız referans çıktısını da tutmak istiyorsanız
farklı bir dizine kaydedin. Sorgu/çıktı dosyası hataları alt süreç komutunun
çıkış kodunu asla değiştirmez. Karşılaştırma standart hataya yazılır,
`comparison.json` olarak kaydedilir ve istendiğinde `report.md` sonuna eklenir.
Kullanılamayan bir anlık görüntü, sıfır hatalı bir referans olarak kabul edilmez.

Yerel veritabanında veya paylaşılan Geko'da saklanan çalıştırmaları karşılaştırmak için
çalıştırma kimliklerini açıkça belirtin:

```sh
geko compare-runs --baseline <baseline-id> --candidate <candidate-id> --json
geko compare-runs --baseline <baseline-id> --candidate <candidate-id> --server https://geko.example.com --json
```

Arayüzdeki **Compare runs** sayfasında aynı kimlikleri kullanın. API,
`GET /api/v1/runs/{runID}` ve
`GET /api/v1/runs/compare?baseline=<id>&candidate=<id>` uç noktalarını sunar;
okuma token'ları yeterlidir. MCP, `baseline_run_id` ve `candidate_run_id` ile
`compare_runs` sunar. Çalıştırma kimlikleriyle yapılan karşılaştırmalar tek bir salt okunur
SQLite anlık görüntüsünü paylaşır. Bir trace'in çalıştırmaya ait olup olmadığı mevcut çalıştırma filtresiyle belirlenir:
span'lerinden herhangi biri o çalıştırma kimliğini taşıyorsa trace o çalıştırmaya
aittir; böylece servisler arası trace'ler bütün kalır.

Sonuçlar grupları şöyle sınıflandırır:

- `newly_observed`: yalnızca adaydan toplanan kanıtlarda bulunur.
- `recurring`: ikisinde de bulunur ve her iki trace sayısı gösterilir.
- `not_observed`: referansta bulunur, adaydan toplanan kanıtlarda yoktur.

**Karşılaştırma durumu, tam sorgularda bile bilinçli olarak `partial` olur.**
Geko saklanan gözlemleri karşılaştırabilir; ancak dışa aktarıcı kapsamını, aynı
isteklerin yürütüldüğünü veya hiçbir verinin örneklenmediğini, gecikmediğini ya
da silinmediğini kanıtlayamaz. Sayılar gönderilen toplam istekleri değil, kanıtlar
toplandığında saklanan trace'leri gösterir. Hiçbir grup otomatik olarak çözülmüş sayılmaz;
bir grubun görülmemesi doğrulanmış bir düzeltme olarak etiketlenmez. Tamamen eksik veya
silinmiş çalıştırmalar, kullanılamayan çıktılar, kısaltılmış grup/bağlam listeleri
ve farklı ya da bilinmeyen giriş uygulaması/servisi/ortamı kapsamı için sonuç
`unavailable` olur; gruplar görülmemiş olarak sınıflandırılmaz. Sürümler farklı olabilir. İsteğin sonraki aşamalarındaki kanıt
kimlikleri kendi ad alanlarını ve ortamlarını korur.

Kaydedilen anlık görüntü, özgün trace'ler silindikten sonra da yakalama anının kaydı
olarak kalır; trace referansları artık açılmayabilir. Daha sonra sorgulanan bir
kimlik yalnızca kalanları okur. Kısmen silinmiş veriler mevcut veritabanından
yeniden oluşturulamaz. Bu durumda kayıp sayısı üretilmez; kapsamın yalnızca saklanan
verilerle sınırlı olduğu uyarısı gösterilir.

### CI referansını açıkça belirtme {#explicit-ci-baseline}

Geko'yu yerel kaynak koddan derleyin ve iş akışınızın indirdiği veya önceki bir
adımdan kopyaladığınız referans `run.json` dosyasını sağlayın. Geko başka bir PR'ın
çıktılarını otomatik seçmez veya indirmez:

```yaml
- uses: ./
  id: evidence
  with:
    geko-binary: ./bin/geko
    run: npm test
    baseline: ./baseline/run.json
    comment: "false"
```

Action, aynı işteki birden fazla çağrı çakışmasın diye çalıştırma kimliğini içeren
bir çıktı adıyla `run.json`, rapor dosyaları ve varsa hatalı trace dışa aktarımlarını
ekler. Çıktılar `run-id` ve `comparison-status` (`partial`, `unavailable` veya
`not_requested`) içerir. Kullanılamayan karşılaştırma uyarı ekler; asla düzeltme
bildirmez veya komutun çıkış durumunu değiştirmez. Hiç hata gözlemlenmese bile
iş özeti karşılaştırmayı içerir.
