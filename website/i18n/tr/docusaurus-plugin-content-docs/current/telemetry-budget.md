# Telemetri bütçesi

Telemetri bütçesi, Geko'nun HTTP veya gRPC üzerinden kabul ettiği OTLP trace'lerini ölçer. `geko.yaml` içinde etkinleştirin:

```yaml
telemetry_budget:
  enabled: true
  default:
    spans_per_hour: 10000
    bytes_per_hour: 10485760
  services:
    - namespace: storefront
      service: checkout
      spans_per_hour: 15000
      bytes_per_hour: 15728640
  attributes: [http.route, url.path, db.query.summary, order.id]
  cardinality_limit: 100
```

Sınırlar her `service.namespace` ve `service.name` çifti için uygulanır. Bir servis girdisi, varsayılan sınırların ikisinin de yerini alır. Sınırın sıfır olması, sınırlama uygulanmadığı anlamına gelir. Raporlar servisleri hacimlerine göre sıralar; sınır aşımlarını ve örnekleme, filtreleme, yüksek kardinaliteli boyutları azaltma önerilerini gösterir. Bütçenin aşılması trace alımını etkilemez.

**Settings → Receiver → Open Telemetry Budget** bölümünü açın veya çalışan Geko sunucusunu sorgulayın:

```sh
geko budget
geko budget --previous --json
geko budget --server https://geko.example.com --json
```

Korunan bir sunucuda okuma token'ı için `GEKO_TOKEN` kullanın. Raporlar mevcut ve önceki UTC saat aralıklarını kapsar. Sayım Geko başladığında başlar. Sayaçlar yeniden başlatmada sıfırlanır. Gözlem başlangıç zamanı, saatin yalnızca bir bölümünün ölçüldüğünü gösterir. `history_days` sıfırken (veya belirtilmediğinde) varsayılan davranış budur. Betikler aynı raporu Geko arayüzünün dinleyicisindeki `GET /api/v1/budget` ile okuyabilir. Önceki saat için `?previous=true` kullanın. `available` alanı, istenen pencerenin izlenip izlenmediğini belirtir.

Baytlar, dışa aktarıcının kodlaması veya sıkıştırmasından bağımsız olarak, kabul edilen span'lerin maskeleme öncesi protobuf boyutunu ölçer. Kaynak ve enstrümantasyon kapsamı sarmalayıcıları, HTTP başlıkları, içe aktarılmış trace'ler ve reddedilen span'ler kapsam dışıdır. Alıcının kabul ettiği yeniden iletilmiş span'ler, alım hacmi tükettikleri için tekrar sayılır.

Kardinalite, seçilen span ve kaynak özniteliklerindeki farklı skaler değerleri ölçer. Varsayılan anahtarlar `http.route`, `url.path`, `db.query.summary` ve `service.instance.id` şeklindedir. Kardinalite takibini kapatmak için `attributes: []` ayarlayın. Geko, anahtarlı parmak izlerini bellekte tutar ve yalnızca öznitelik adlarını ve sayıları döndürür. Bir öznitelik için 256 farklı parmak izinden sonra sayı bir alt sınır olur. İzlenen servis satırı sayısı sınırlıdır. Ek servisler **Other services** altında toplanır; yapılandırılmış servis sınırları için özel satırlar ayrılır.

## İsteğe bağlı hacim geçmişi {#optional-volume-history}

**Henüz yayımlanmamış, kaynak kodda bulunan özellik:** kalıcı geçmiş ve `--hour` için v0.2.0 sonrasında kaynak koddan derlenmiş bir sürüm gerekir. Bunları YAML içinde açıkça etkinleştirin:

```yaml
telemetry_budget:
  enabled: true
  history_days: 7  # 0 disables history; 1–30 retains hourly checkpoints
```

**Budget** sayfasında bir UTC saati seçilebilir. CLI/API aynı pencereyi sunar:

```sh
geko budget --hour 2026-11-24T08:00:00Z --json
geko budget --server https://geko.example.com --hour 2026-11-24T08:00:00Z
# GET /api/v1/budget?hour=2026-11-24T08:00:00Z
```

Önceki oturumların kontrol noktalarında saklanan toplamları canlı sayaçlarla birleştirilir. Eski sayaçlar alım sürecine geri yüklenmez ve mevcut oturum iki kez sayılmaz. Kardinalite kümeleri/parmak izleri hiçbir zaman kalıcı olarak saklanmaz. Yeni kontrol noktaları sınırlandırılmış öznitelik adlarını ve farklı değer sayılarını saklar (servis başına en fazla sekiz anahtar, her biri en fazla 256). Geçmiş raporları her anahtar için oturumlarda görülen en yüksek farklı değer sayısını alır ve **at least** olarak işaretler; tanımlayıcıları kalıcı olarak saklamadan oturumlar arası birleşimi hesaplayamazlar. Sayılar hiçbir zaman toplanmaz. Sayı içermeyen eski kontrol noktaları kardinalite kapsamını kısmi veya kullanılamaz olarak işaretler. Uyarı olmaması, kardinalitenin düşük olduğunu göstermez. Geçmiş satırlarındaki sınırlar mevcut yapılandırmayı kullanır.

Önceki saate göre değişimler, yalnızca gözlemlenen her iki aralık da kendi UTC saatlerinin tamamını boşluk veya belirsiz biçimde örtüşen oturumlar olmadan kapsadığında görünür. Devam eden bir saat, kesinti veya eksik kontrol noktası sıfır trafik olarak yorumlanmaz. Bir taşma satırı trafiğin tamamının servislere dağıtılmasını engellediğinde servis başına değişimler gösterilmez. Kaynak veriler, kısmi olduğu açıkça belirtilerek kısmi pencereler için yine de gösterilebilir.

### Kalıcılık, depolama ve yazma çekişmesi {#durability-storage-and-contention}

- Alıcının mevcut onay davranışı değişmez: kabul edilen trace span'leri hâlâ SQLite işlemlerinin kalıcı olarak kaydedilmesini bekler. Geçmiş, **her kaydın saklanmasının garanti edilmediği bir raporlama özelliğidir**; ek bir alım işlemi veya eksiksiz bir teslimat kaydı değildir.
- Dakikada bir çalışan bir arka plan görevi, birikimli oturum/saat toplamlarını kontrol noktasına kaydeder ve düzgün HTTP/gRPC kapanışından sonra son bir deneme yapar. Bir çökme, son başarılı kontrol noktasından sonraki hacim bilgisinin kaybolmasına yol açabilir; depolamanın meşgul veya dolu olması bu aralığı bir dakikanın ötesine uzatabilir. Gözlem aralıkları kaydedilen kapsamı gösterir; eksik aralıkların bulunduğu saatler tam olarak ölçülmüş sayılmaz.
- Aynı oturum/saat için yinelenen güncellemeler aynı sonucu verir. Güncellemeler mevcut sıralı yazıcıyı kullanır ve 50 ms'lik bağlam süresiyle sınırlıdır; alım yoğun olduğunda önceliği ona bırakır. Kısa süreli SQLite yazma çekişmesi yine de mümkündür; başarısız bir kontrol noktası canlı sayaçları bellekte bırakır. Trace'leri hiçbir zaman silmez ve kontrol noktası hataları dışa aktarıcılara döndürülmez. Alım mevcut kapasite politikasını korur.
- Kontrol noktaları `max_db_mib` değerini paylaşır. Kullanılan alan %90'a yaklaştığında veya WAL baskısı oluştuğunda, trace'lere yer bırakmak için yazma tahminine göre kontrol noktası kaydı atlanır. Geçmiş yine de paylaşılan depolama bütçesinin bir kısmını tüketir. En fazla 1024 oturum/saat satırı vardır; her biri 256 servis satırı ve 256 KiB ile sınırlıdır. Bu sınıra ulaşıldığında atılan eski satırlar sayılır ve açıklanır; fazla servis kimlikleri **Other services** içinde kalır.
- Saklama temizliği başarılı kontrol noktalarında çalışır. Geçmişin devre dışı bırakılması yazmaları durdurur ve önceden saklanan satırları silmez. Salt okunur mod, kontrol noktalarını kaydeden arka plan görevini başlatmadan geçmişi sunar. SQLite dosya alanının geri kazanılması mevcut sıkıştırma politikasını kullanmaya devam eder.

Ham değerler, istisna verileri, kardinalite parmak izleri, token'lar ve geçmişteki sınır yapılandırması kontrol noktası yüklerinde bulunmaz. Yalnızca normalleştirilmiş servis kimliği, hacim sayaçları, sınırlandırılmış öznitelik adları/sayıları ve gözlem aralıkları kalıcı olarak saklanır.

Yerel yazma aşaması stres karşılaştırması, üretimde dakikada bir çalışan arka plan görevinden çok daha sık olacak şekilde her 32 dışa aktarımda bir kontrol noktası denemesi kullanır. Ham çalıştırmalar `docs/benchmarks/2026-11-24-budget-history-write-stage.txt` içindedir; dönüşümlü A/B turları ayrı kaydedilir. Bu Windows ölçümleri yazma aşamasını yalıtır; Linux/ağ ölçümlerinin referansı veya işlem hacminde iyileşme kanıtı değildir. Turlar arasındaki disk/ana makine değişkenliği belirgin düzeyde kalır.

Son dönüşümlü, sabit 128 dışa aktarımlı turlarda kontrol noktaları olmadan 14.47 ms/dışa aktarım, her 32 dışa aktarımda bir kontrol noktası denemesiyle 11.92 ms/dışa aktarım kaydedilmiştir (tur ortalamalarının medyanları). Geçmiş içeren her tur gerçek kontrol noktaları kaydetmiştir. Ana makine/disk değişkenliği, bunun alım hızlanması veya kesin bir ek yük sınırı olarak yorumlanmasını engeller. Kayıt, komutları, çalıştırma sırasını, çalıştırılabilir dosyanın ve kaynak kodun karmalarını içerir: [`2026-11-24-budget-history-paired.json`](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-24-budget-history-paired.json). Yazma aşaması modlarını şu komutla yeniden üretin:

```sh
go test ./internal/storage/sqlite -run '^$' -bench '^BenchmarkBudgetHistoryWriteStage$' -benchtime=128x -count=3
```

Üretimdeki arka plan görevi dakikada bir çalışır; stres testinin sıklığı, gerçek bir iş yükünde oluşacak gecikme maliyetini kesin olarak göstermez.

## Çalışırken raporlama sınırlarını değiştirin {#change-reporting-limits-while-running}

v0.2.0 sonrasında kaynak koddan derlenen sürümlerde bir yönetici **Settings → Budget limits** bölümünü açabilir, raporlama YAML'ını düzenleyebilir ve **Save Budget limits** seçeneğini kullanabilir. Bütçe önceden etkinleştirilmiş, yapılandırma yüklenmiş ve dosya yazılabilir durumda olmalıdır. Değişiklikler; hacmi, kardinalite gözlemlerini veya geçmişi sıfırlamadan mevcut izleyiciye uygulanır. Hem canlı hem de geçmiş raporlar mevcut sınırları kullanır. Toplanacak öznitelikleri değiştirmek veya bütçeyi etkinleştirip devre dışı bırakmak hâlâ yeniden başlatma gerektirir. Geçmişin saklama süresi **Operational settings** altında değiştirilebilir.

Doğrulama, kaynaklar, satır sınırları ve yönetici API'si için [Canlı bütçe raporlama sınırlarına](configuration.md#live-budget-reporting-limits) bakın.

Geçmişi etkinleştirip devre dışı bırakmak ve saklama süresini değiştirmek için **Settings → Operational settings** bölümünü kullanın. Kalıcı saklama ve silme etkileri, uygulamadan önce önizlemede gösterilir ve onay gerektirir. Kontrol noktalarını kaydeden mevcut tek arka plan görevi, geçmiş devre dışıyken zamanlanmış kayıtları atlar; sayaç ve oturum durumu korunur. [İşletim politikalarına](configuration.md#operational-policies-preview-and-apply) bakın.

## Raporlardaki ölçüm kapsamı {#measurement-coverage-in-reports}

`measurement_coverage`, kabul edilip başarıyla saklanmış OTLP trace span'lerini ve gizlilik filtresinden önceki `proto.Size(Span)` baytlarını tanımlar. Baytlar; Resource ve InstrumentationScope mesajlarını, OTLP istek sarmalayıcılarını, sıkıştırmayı, taşıma çerçevelemesini ve ağ trafiğini kapsamaz. Reddedilmiş/başarısız dışa aktarımlar, içe aktarılmış trace'ler, metrikler ve günlükler bu sayaçların dışındadır. Bu sayaçlar ağ kullanımını veya faturalanacak miktarı tahmin etmez. `cardinality_coverage`; süreç içi gözlemleri, geçmişteki oturum maksimumlarına dayalı alt sınırları, kısmi geçmiş kapsamını ve kullanılamayan sayıları birbirinden ayırır. Geçmiş sayıları, olağan kontrol noktası kaydı ve yeniden başlatma sonrasında korunur. Kontrol noktasına kayıt garanti edilmez; kayıt başarısız olduğunda veya henüz yapılmadığında en yeni sayılar kaybolabilir.
