# Sentetik bir kusurun gerçek bir ajanla incelenmesi

Bu örnekte, önceden bağlamı olmayan bir kodlama ajanı bilerek bozulmuş bir Go test düzeneğini gerçek Geko MCP kanıtlarıyla inceler. Ardından kusur düzeltilir ve test yeniden çalıştırılır. Bir üretim olayı, insanlarla yapılan kullanılabilirlik çalışması veya ajan başarı oranı kıyaslaması değildir. Depoya eklenmiş [örnek](https://github.com/YunusEmreAlps/geko/blob/master/examples/agent-investigation/quote.go) doğrudur; test düzeneği kusuru yalnızca ayrı bir deneme kopyasına ekler.

## Başarısız çalıştırmayı yeniden üretin {#reproduce-the-failing-run}

`go.mod` dosyasında belirtilen Go sürümünü, Python 3'ü ve bu yerel kaynak koddan derlenmiş bir Geko çalıştırılabilir dosyasını kullanın. Betik yalnızca Python standart kütüphanesini ve deponun mevcut resmî OpenTelemetry Go SDK bağımlılıklarını kullanır. Bağımlılık kurmaz veya barındırılan bir modeli çağırmaz. Entegrasyon ortamınız ağa erişemiyorsa Go'nun eksik modül bağımlılıklarını önceden indirmesini sağlayın.

```sh
go build -o bin/geko-walkthrough ./cmd/geko
python scripts/agent-walkthrough.py --binary bin/geko-walkthrough --work-dir bin/quote-investigation --phase baseline
```

Windows'ta `bin/geko-walkthrough.exe` kullanın. Çalışma dizini yeni olmalıdır. Test düzeneği `go.mod`, `go.sum` ve örneği bu dizine kopyalar, yalnızca miktar değerinin başındaki ve sonundaki boşlukları temizleyen işlemi kaldırır ve şunu çalıştırır:

```sh
geko run --report <work-dir>/baseline -- go test -count=1 -v ./source
```

Özgün test iş yükü, birim fiyat 500 iken hem `"2"` hem de `" 2 "` girdilerini kontrol eder; ikisi de 1000 üretmelidir. Başlangıç çalıştırmasında ikinci doğrulama bilerek başarısız olur. Go SDK, yığın izi içeren gerçek bir `*strconv.NumError` istisnası üretir, hata durumunu ayarlar, `geko run` tarafından sağlanan çalıştırma kimliğini devralır ve test süreci çıkmadan önce toplu dışa aktarıcısını eşzamanlı biçimde kapatır. Test düzeneği etiketlenmiş iki span/trace ve bir başarısız trace zorunlu tutar; alt sürecin çıkış kodu olan 1'i değiştirmeden `baseline/command.json` içine kaydeder.

Ayrı bir geçici Geko süreci, rastgele bir geri döngü portu ve çalışma dizinindeki bir veritabanını kullanır. MCP veritabanını salt okunur açmadan önce bu süreç bir `finally` bloğunda sonlandırılır. Test düzeneği, kişisel bir Collector, token veya veritabanının seçilmemesi için devralınmış `GEKO_*` ve `OTEL_*` ayarlarını temizler. Yerel geri döngü adresine gönderilen istemci istekleri de dâhil olmak üzere yerel soketleri açma izni gerekir.

## Kodu değiştirmeden önce inceleyin {#investigate-before-changing-the-code}

Betik, JSON-RPC kullanarak gerçek `geko mcp` stdio uç noktasını başlatır ve `baseline/run.json` içindeki grup kimliğiyle `investigate_group` çağırır. Gerçek istek/yanıt dökümünü, ayrıştırılmış inceleme sonucunu, test çıktısını, taşınabilir çalıştırma anlık görüntüsünü ve Geko hata raporunu `baseline/` içine kaydeder.

Kodlama ajanına yalnızca çalıştırmada elde edilen şu dosyaları ve deneme kopyasındaki kaynak kodu verin:

- `baseline/investigation.json` ve `baseline/mcp-transcript.json`;
- `baseline/run.json`, `baseline/command.stdout.txt`, `baseline/command.stderr.txt`;
- `source/quote.go` ve `source/quote_test.go`.

Ajandan hatayı kaynak ve trace/span başvurularıyla açıklamasını, en küçük düzeltmeyi önermesini ve doğrulamayı belirtmesini isteyin. Bunu aşağıdaki düzeltmeyi açıklamadan önce yapın. Test düzeneği bir ajan yanıtı üretmez veya betiği yeniden çalıştırmanın yeni bir kodlama ajanı incelemesi gerçekleştirdiğini varsaymaz.

İlgili kanıt, başında ve sonunda boşluk bulunan girdinin ayrıştırılması sırasında oluşan bir istisnadır. Yığın izi, `Quote` işlevini ve testte bu işleve yapılan çağrıyı gösterir. Girdi sözleşmesi ve test, baştaki ve sondaki boşluklara izin verildiğini ortaya koyar. En küçük düzeltme, `strings` paketini içe aktarmak ve birim fiyatla çarpmadan önce `strings.TrimSpace(quantity)` değerini ayrıştırmaktır. Bu değişikliği `<work-dir>/source/quote.go` dosyasına uygulayın.

## Aynı iş yükünü doğrulayın {#verify-the-same-workload}

```sh
python scripts/agent-walkthrough.py --binary bin/geko-walkthrough --work-dir bin/quote-investigation --phase verify
```

Doğrulama, deneme kopyasındaki kaynak kodu veya testi değiştirmez. Aynı test komutunu `geko run --baseline baseline/run.json --report verify` ile yürütür; alt süreç çıkışının 0, etiketlenmiş trace sayısının iki ve başarısız trace sayısının sıfır olmasını zorunlu tutar; açıkça belirtilen iki çalıştırma kimliğiyle gerçek MCP `compare_runs` aracını çağırır. Anlık görüntülerin kullanılabilir olduğu, kapsamın `partial` olduğu ve özgün grubun `not_observed` olarak sınıflandırıldığı bir karşılaştırmayı zorunlu tutar. Her iki tam anlık görüntü ve karşılaştırma diskte kalır.

Başarılı doğrulama, bu girdi sözleşmesi için olumlu kanıttır. Kaydedilmiş aday çalıştırmada istisna görülmemesi tek başına genel bir düzeltmeyi veya tam dışa aktarım kapsamını kanıtlamaz. Sayılar saklanan kanıtları tanımlar. Bu küçük test düzeneği gecikme, işlem hacmi, üretim güvenilirliği veya ajan performansı hakkında hiçbir iddiada bulunmaz.

## Taşınabilir bir kanıt paketi ekleyin {#include-a-portable-evidence-package}

Kaynak koddan derlenen sürüm, kanıtların isteğe bağlı olarak çevrimdışı aktarılmasını da destekler. **Yeni** bir çalışma dizini kullanın ve her iki aşamaya da `--package-evidence` ekleyin:

```sh
python scripts/agent-walkthrough.py --binary bin/geko-walkthrough --work-dir bin/packaged-investigation --phase baseline --package-evidence
# Inspect the evidence, then repair only source/quote.go as described above.
python scripts/agent-walkthrough.py --binary bin/geko-walkthrough --work-dir bin/packaged-investigation --phase verify --package-evidence
```

Her aşama, gerçek çalıştırma/MCP kontrollerinden sonra `geko evidence preview`, `pack` ve `inspect` komutlarını çalıştırır. Raporların yanında katı trace maskelemesiyle `baseline-package/` veya `verify-package/` oluşturur ve ilgili raporun içine `evidence-package.json` kaydeder. Mevcut paket dizinleri reddedilir. Bir hata veya zaman aşımı test düzeneğini başarısız kılar ve kısmi çıktıları incelenmek üzere bırakır; yeniden denemede yeni bir çalışma dizini kullanın. Bayrak olmadan mevcut adım adım örnek değişmez. Bu komutlar kaynak koddan derlenmiş bir sürüm gerektirir ve v0.2.0'da bulunmaz.

Başlangıç paketi bir başarısız trace içerir. Doğrulama paketi, yeniden hesaplanan `comparison.json` dosyasını içerir; başarısız trace dosyası içermez. Her iki anlık görüntü de hâlâ saklanmış iki trace'i tanımlar; başarılı trace'ler hata raporuna otomatik olarak eklenmez. Alt sürecin başlangıç çıkışı 1 ve doğrulama çıkışı 0, paketin bütünlük sonucundan ayrı olarak `command.json` içinde kalır. Paketler taşınabilir bir test sonucu sözleşmesi sunmaz; komut çıktısını, MCP dökümlerini, kaynak kodunu, kimlik bilgilerini ve özgün, serbest biçimli Markdown raporunu içermez.

Bütünlük kontrolü, paketin gizliliğini veya kimin tarafından oluşturulduğunu doğrulamaz. Katı trace maskelemesi, anlık görüntü meta verilerindeki tüm hassas etiketleri kaldırmaz; paylaşmadan önce dosyaları gözden geçirin. Karşılaştırma `partial` olarak kalır ve `not_observed`, genel olarak kanıtlanmış bir düzeltme anlamına gelmez. [Çevrimdışı paketlerin anlamına](evidence.md) bakın. Barındırılan bir model veya test adaptörü çağrılmaz ve bu betikli iş akışını tekrarlamak, başka bir bağımsız ajan veya katılımcı incelemesi kaydetmez.

## 2026-11-27 tarihinde kaydedilen inceleme {#recorded-investigation-on-2026-11-27}

Gerçek çalıştırma kimlikleri, kaynak konumları, istisna kanıtları, ajan bulgusu ve önce/sonra doğrulaması için [kısa gözlem kaydına](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-agent-walkthrough.json) bakın. Önceden bağlamı olmayan inceleme ajanına, düzeltme uygulanmadan önce başlangıç kanıtları ve bozuk kaynak kodu verilmiştir. Hiçbir konuşma simüle edilmemiştir. Başlangıç çalıştırmasının `successful_baseline` alanı null değerindeydi; HTTP kullanmayan bu test düzeneği, Geko'ya başarılı bir istekle karşılaştırma yapabileceği veri sağlamamıştır. Kontrol alt testinin başarılı olması bu eksikliği gidermediğinden, sınırlama kayıtta korunmuştur.
