# Uygulamanızı bağlayın

Dışa aktarıcı ayarları, portlar ve alıcı sınırları. [Dokümantasyon dizini](README.md).

OpenTelemetry trace dışa aktarıcınızı Geko'ya yönlendirin. Uygulamanız kendi portunu kullanmaya devam eder; Geko 4318 portunu dinler.

Resmî SDK'ları kullanan çalıştırılabilir uygulamalar için [Go checkout örneğine](https://github.com/YunusEmreAlps/geko/blob/master/examples/go/README.md) ve [Node.js, Python, Java ve .NET örneklerine](https://github.com/YunusEmreAlps/geko/blob/master/examples/sdk/README.md) bakın. Bunlar gerçek HTTP isteklerini kaydeder ve çıkmadan önce bekleyen dışa aktarımları tamamlar. **Connect** sayfasında bir örneği çalıştırmadan önce 60 saniyelik bir kontrol başlatın, ardından yeni kabul edilen telemetriyi görmek için **Check again** seçeneğini kullanın. Yalnızca bir trace kimliğinin yazdırılması teslimatı kanıtlamaz.

## Trace'leri varsayılan HTTP alıcısına gönderin {#send-traces-to-the-default-http-receiver}

İzleme kodu eklenmiş uygulamanızı başlatmadan önce bu değerleri ayarlayın. Geko arayüzü ve HTTP alıcısı varsayılan olarak `http://127.0.0.1:4318` adresini paylaşır.

```sh
# bash / zsh
export OTEL_SERVICE_NAME=orders-api
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=http/protobuf
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:4318/v1/traces
```

```powershell
# PowerShell
$env:OTEL_SERVICE_NAME = 'orders-api'
$env:OTEL_EXPORTER_OTLP_TRACES_PROTOCOL = 'http/protobuf'
$env:OTEL_EXPORTER_OTLP_TRACES_ENDPOINT = 'http://127.0.0.1:4318/v1/traces'
```

Uygulamanıza bir istek gönderin, ardından **Settings → Receiver** bölümünü açın. Burada geçerli trace uç noktası, son kabul edilen dışa aktarım ve nedene göre ret sayıları gösterilir.

> **Önemli:**
> HTTP alıcısı, sıkıştırılmamış veya gzip ile sıkıştırılmış OTLP protobuf (`http/protobuf`) ya da JSON (`http/json`) kabul eder. `grpc_addr` yapılandırıldığında OTLP/gRPC kullanılabilir. Bazı SDK'lar varsayılan olarak 4317 portunda gRPC kullanır; bu yüzden SDK protokolünü ve uç noktasını etkin bir alıcıyla eşleştirin.

| Sınır | Değer | Sonuç |
| --- | --- | --- |
| İstek gövdesi | Gzip öncesinde ve sonrasında 4 MiB | HTTP 413 |
| İstek başına span | 2048 | HTTP 413. SDK varsayılanları (512) uygundur; gerekirse Collector'ın toplu işlem boyutunu azaltın. |
| Bir toplu işlemdeki geçersiz span'ler | Tek tek atılır | Geçerli span'ler saklanır. Yanıt `partial_success` bildirir ve **Settings** bunları sayar. |
| Eşzamanlı dışa aktarımlar | Varsayılan olarak 4; yapılandırılabilir | `Retry-After` ile HTTP 503 |

Yerel bir OpenTelemetry Collector gibi başka bir süreç zaten 4318 portunu kullanıyorsa farklı bir [`listen_addr`](configuration.md) ayarlayın ve yeni trace uç noktasını **Settings → Receiver** bölümünden kopyalayın.

## Ayrı portlar veya gRPC kullanın {#use-separate-ports-or-grpc}

OTLP/gRPC ve arayüz için ayrı bir port isteğe bağlıdır. Örneğin `geko.yaml` dosyasına şu ayarları ekleyip Geko'yu yeniden başlatın:

```yaml
listen_addr: "127.0.0.1:14318"
grpc_addr: "127.0.0.1:14317"
dashboard_addr: "127.0.0.1:8081"
```

Arayüzü `http://127.0.0.1:8081` adresinde açın. HTTP trace'lerini `http://127.0.0.1:14318/v1/traces` adresine gönderin veya SDK'nızı gRPC için yapılandırın:

```sh
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=grpc
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:14317
```

Bunlar SDK ortam ayarlarıdır; kabuğunuzun ortam değişkeni sözdizimini kullanın. PowerShell için `$env:NAME = 'value'` kullanın. Bir gRPC uç noktasında `/v1/traces` son eki bulunmaz. Kullanılabilir olduğunda standart gRPC portu için `127.0.0.1:4317` kullanın. Yukarıdaki alternatif portlar yerel bir Collector ile çakışmayı önler. `dashboard_addr` ayarlanmışsa arayüzü ve sorgu API'sini yalnızca bu dinleyici sunar; HTTP alımı `listen_addr` üzerinde kalır. Dinleyiciler varsayılan olarak geri döngü adresini kullanır. `geko doctor`, yapılandırılmış her portu kontrol eder. Her iki aktarım protokolü de maskeleme, kapasite politikası, kabul sınırları ve **Settings** bölümünde gösterilen alıcı sayaçlarını paylaşır.

## Trace görünmüyorsa {#if-the-trace-does-not-appear}

| Belirti | Kontrol |
| --- | --- |
| Bir trace kimliği yazdırılıyor ancak Geko'da trace yok | Bir kimliğin üretilmesi, dışa aktarımın ulaştığını kanıtlamaz. SDK dışa aktarım hatalarını okuyun, toplu işlem gecikmesini bekleyin ve kısa ömürlü dışa aktarıcıların bekleyen verilerini gönderip bunları kapatın. |
| `HTTP response to HTTPS client` | Geko'nun varsayılan yerel alıcısı `https://` yerine `http://` kullanır. Uygulamayı başlatmadan önce açık bir uç nokta URL'si ayarlayın. |
| Dışa aktarıcı 4317 portunu deniyor | 4318 üzerinde HTTP/protobuf yapılandırın veya `grpc_addr` ayarını açıkça etkinleştirip gRPC kullanın. |
| Adres zaten kullanımda | Uygulamanız kendi portunu kullanmaya devam eder. Bir Collector zaten 4318'i kullanıyorsa Geko'nun dinleyicisini değiştirin, ardından dışa aktarıcı uç noktasını güncelleyin. |
| İstekler çalışıyor ancak dışa aktarımlar ulaşmıyor | Bir SDK/ajan kurulu olduğunu ve izleme kodunun etkin olduğunu doğrulayın. Ortam değişkenleri bir dışa aktarıcıyı yapılandırır; izleme kodu eklemez. |
| Dışa aktarımlar reddediliyor | HTTP/gRPC yanıtını, token'ı, ad alanı kısıtlamalarını ve alıcı sınırlarını kontrol edin. İlgili katman için **Settings** sayaçlarını ve Geko günlüklerini kullanın. |
| Dışa aktarım başarılı ancak trace listede yok | Uygulama/servis/zaman filtrelerini kontrol edin. Başarılı trace'ler için de **Traces → All traces → Go to trace ID** yolunu kullanın; saklama politikası veya kapasite nedeniyle veri çıkarma işlemi eski verileri kaldırabilir. |

## Teslimat kanıtlarını izleyin {#follow-delivery-evidence}

v0.2.0 sonrasında kaynak koddan derlenen sürümlerde **Connect → Delivery diagnostics**, mevcut dört kaynağı bir araya getirir. Açılır bölüm 60 saniyelik bir kontrol başladığında açılır; tanılama kaynaklarından biri okunamasa bile dışa aktarıcı kurulumuna devam edilebilir.

| Aşama | Kanıt ve kapsam | Sonraki adım |
| --- | --- | --- |
| Servis gözlemi | Kontrol penceresinde seçilen servis ve ad alanıyla eşleşen, yakın zamanda kalıcı olarak kaydedilmiş bir dışa aktarım; kimlik bilgilerinin ya da aktarım protokolünün doğruluğunu kanıtlamaz. | Bir istek üretin, tekrar kontrol edin, ardından gözlemlenen veya saklanan servis trace'lerini açın. Örnek bulunmaması, izleme kodunun bulunmadığını kanıtlamaz. |
| Alıcı | Bu alıcı başladığından beri tüm uygulamalar için biriken kabul edilen dışa aktarım sayıları, kısmi retler ve ret nedenleri. | Dışa aktarıcı yanıt kodlarını uç nokta/protokol, toplu işlem sınırları, ad alanı/Host kısıtlamaları ve kabul/depolama ayarlarıyla karşılaştırın. Kimlik doğrulama hataları alıcı sayaçlarından önce gerçekleşir; Geko günlüklerini inceleyin. |
| Depolama | Sınırlandırılmış bir meta veri okuması: ana dosyanın, WAL dosyasının ve yeniden kullanılabilir alanın bayt cinsinden boyutu, kapasite politikası, sabitlenmiş trace'ler ve kalıcı veri çıkarma/ret sayaçları. Bu sayaçlar veritabanının ömrünü kapsar. | Depolama ve saklama ayarlarını gözden geçirin; bütünlük ve port kontrolleri için mevcut `geko doctor` komutunu kullanın. Sınırına ulaşmış bir dosya yeniden kullanılabilir sayfalara yazmayı hâlâ kabul edebilir ve sayaçlar hangi trace'in eksik olduğunu gösteremez. |
| Collector | Kaynakların yapılandırılıp yapılandırılmadığı ve bu sunucu oturumunda açıkça istenmiş son Collector Doctor raporunun zamanı, kapsamı ve önem derecesine göre bulgu sayıları. | Tam kanıtlar ve öneriler için **Inspect Collector** seçeneğini açın; **Back to connection check**, seçilen servis/uygulama/protokol/token adını ve gözlem başlangıcını korur. |

**Connect** sayfasını açmak veya yenilemek hiçbir zaman bir Collector'dan metrik çekmez ya da arka planda düzenli sorgulama başlatmaz. **Collector Doctor** açıldığında veya bu sayfada **Refresh** ya da ölçüm karşılaştırması istendiğinde mevcut inceleme çalıştırılır ve paylaşılan özet güncellenir. Beş dakikadan eski özetler eski olarak etiketlenir; her özet geçmişe ait kanıttır, Collector'ın o anki durumunun veya bu servisin verilerinin ulaştığının kanıtı değildir. Geko yeniden başlatıldığında özet temizlenir. Doğrudan Geko'ya dışa aktaran bir SDK için Collector kontrolü gerekmez. Paylaşılan özet ham bulgular, yapılandırma yolları, metrik URL'leri veya kimlik bilgileri içermez. Collector kontrolleri ve bağlantı kontrolüne dönüş mevcut arayüz erişim kurallarını korur ve JavaScript olmadan çalışır.

Depolama tanılaması arayüzün sorgu kabul mekanizmasını paylaşır ve 500 ms ile sınırlıdır. Sistem meşgulse, okuma başarısız olursa veya iptal edilirse **Unavailable** gösterilir. Kurulum tam veritabanı taraması için bekletilmez ve veritabanı bütünlüğünün kontrol edildiği izlenimi verilmez. Bu sayfa dinleyici kullanılabilirliğini, SDK TLS yapılandırmasını veya haricî ağ üzerinden teslimatı sınamaz. Mevcut `geko doctor` ve `geko doctor --collector` komutlarının davranışı korunur.

## Yakalanan OpenTelemetry bağlamı {#captured-opentelemetry-context}

v0.2.0 sonrasında kaynak koddan derlenen sürümler sınırlandırılmış Span Links verilerini, bayrakları, filtrelenmiş trace durumunu, kaynak/kapsam şema URL'lerini ve üreticinin bildirdiği atılan öğe sayılarını korur. Trace inceleyici, **SDK-reported drops** ile **Geko filtering** bilgilerini ayırır. Bunlar yalnızca alınan span'e ilişkin gözlemlerdir; verinin uçtan uca eksiksiz olduğunu göstermez. Filtrelenmiş öznitelik sayıları, çıkarılan anahtar/değer çiftlerini belirtir; saklanan metin de maskeleme sonucu değiştirilmiş değerler içerebilir. Hiçbir sayaç tüm hassas metnin tespit edildiğini kanıtlamaz. SDK sayaçları, Geko'ya ulaşmadan önce örneklemeyle tamamen elenen trace'leri saymaz.

Mevcut veritabanı kayıtları korunur. Bu kayıtların yeni meta veri alanı varsayılan olarak bilinmiyor değerini alır; bu, atılan öğe sayısının sıfır olduğu anlamına gelmez. Geçersiz/sıfır bağlantı kimlikleri ve span başına 128'i aşan bağlantılar, diğer alanları geçerli olan span atılmadan çıkarılır ve sayılır. Bağlantılar, başvurulan trace'i/span'i açar; hedef örnekleme, ayrı dışa aktarımlar veya saklama politikası nedeniyle bulunmayabilir. Her olayda, üreticinin bildirdiği atılan öznitelik sayısı korunur.

İstisna olmayan olaylar `retry.attempt`, `retry.count`, `retry.delay_ms`, `error.type`, `event.name`, `event.domain` ve `messaging.operation.type` skaler alanlarını korur. Diğer tam anahtar adlarını YAML içinde açıkça ekleyin:

```yaml
attribute_retention:
  resource: [project.revision]
  scope: [library.mode]
  span: [order.id, custom.enabled]
  event: [retry.reason]
  link: [link.kind]
```

Listeler konum başına en fazla 32 tam anahtar adı kabul eder ve yeniden başlatma gerektirir. Joker karakterler, ayrılmış `geko.*` anahtarları ve bilinen kimlik bilgisi/yük anahtarları reddedilir. İsteğe bağlı olarak saklanan değerler aynı şekilde, bilinen kalıplara göre metin maskelemesinden geçer; hassas veriler her zaman tanınabilir bir kalıp içermeyebilir. Desteklenen değerler metinler, işaretli tamsayılar, boole değerleri ve sonlu çift duyarlıklı sayılardır. Diziler/eşlemeler/baytlar sessizce metne dönüştürülmez; çıkarılır ve sayılır. Ek metinler 1024 UTF-8 baytıyla sınırlandırılır; yerleşik alanlar mevcut sınırlarını korur. Tam tamsayı değerleri, float64 üzerinden dönüşüm yapılmadan depolama ve OTLP dışa aktarımında korunur.

Katı maskeleme bu ek anahtar listelerini yok sayar ve trace durumunu atar. Korunan öznitelik arama anahtarları, saklanmaları da seçilmiş olsa bile yalnızca HMAC olarak kalır. Şema URL'leri; kimlik bilgisi, sorgu veya parça içermeyen, sınırlandırılmış HTTP(S) URL'leri olmalıdır; geçersiz veya gizlilik filtresine takılan meta veriler çıkarılır ve sayılır.

Trace ve paket indirmeleri mevcut gizlilik politikasını ve yapılandırılmış ek anahtar listelerini yeniden uygular. Standart OTLP alanları izin verilen üretici bağlamını korur. Ayrılmış `geko.otel.*` skaler özniteliklerinden oluşan küçük ve sürümlenmiş bir küme, Geko filtreleme sayılarını ve eski yakalama durumunu Geko dışa aktarımı/geri yüklemesi boyunca taşır. Bunlar güvenilir kabul edilmeyen aktarım tanılama bilgileridir; üreticinin bildirdiği atılan öğe sayıları gibi sunulmaz ve verinin özgün olduğunu kanıtlamaz. Diğer arka uçlar bunları yok sayabilir. Bir dosya geri yüklenirken alıcı Geko örneğinin kendi politikası uygulanır ve yeni filtreleme sayıları bildirilen sayılara eklenir.

Test edilen protokol matrisi ve bunun nasıl yeniden üretileceği için [SDK/Collector uyumluluk kontrollerine](otel-compatibility.md) bakın.

## Bağımlılık etiketlerini yakalayın {#capture-dependency-labels}

Kaynak derlemesindeki bağımlılık haritası, saklanan span özniteliklerini kullanır.
Best-effort mod seçili `db.*`/`rpc.*` alanlarını ve HTTP yöntemlerini zaten saklar;
mesajlaşma sistemi, hedefi veya sunucu adreslerini varsayılan olarak saklamaz.
Bunlara ihtiyacınız varsa aşağıdaki tam anahtarları mevcut YAML ayarlarınıza
ekleyip Geko'yu yeniden başlatın:

```yaml
attribute_retention:
  span:
    - messaging.system.name
    - messaging.system
    - messaging.operation.type
    - messaging.destination.template
    - messaging.destination.name
    - server.address
    - server.port
```

Instrumentation'ın ürettiği modern veya eski sistem anahtarını kullanın. Harita,
span kind ile uyumlu create/send/receive/process/settle aktivitelerini tanır;
yalnızca PRODUCER veya CONSUMER türü, Kafka'yı belirlemeye yetmez. Saklanmış hedef
şablonu, hedef adına tercih edilir. Hedef/adres etiketleri müşteri veya iç altyapı
bilgisi içerebilir; yalnızca ihtiyaç duyduğunuz alanları saklayın. Mevcut
best-effort maskeleme ve boyut sınırları geçerlidir. Strict mod ek yakalama
anahtarlarını yok sayar; korumalı öznitelik araması HMAC olarak kalır. Daha önce
elenmiş değerler geri getirilemez. Harita için mesaj kimliği, payload veya SQL
metni gerekmez. [Bağımlılık işlemlerini inceleyin](investigate.md#inspect-dependency-operations).

## Alım doygunluğu ve eşzamanlılık {#ingest-saturation-and-concurrency}

Yapılandırılmış tüm eşzamanlı işlem yuvaları doluyken HTTP/gRPC dışa aktarımları, mevcut iki saniyelik kabul süresi sınırı içinde FIFO sırasıyla bekler. Serbest kalan bir yuva, kuyruktaki en eski geçerli dışa aktarım uyandırılmadan önce ona ayrılır. İptal/zaman aşımı ayrılmış kapasiteyi geri verir. Geri yüklemeler aynı kabul mekanizmasını beklemeden kullanır ve kuyruktaki dışa aktarımların önüne geçemez. Çalışma sırasında sınır azaltıldığında zaten kabul edilmiş işler tamamlanır.

Tek yazıcı doygunluğa ulaştığında daha fazla SDK dışa aktarıcısı kuyruk gecikmesini artırabilir; `ingest_concurrency` değerini artırmak SQLite yazıcısı eklemez. Kapasiteyi tek bir ölçüm değerine göre değerlendirmek yerine sabit iş miktarıyla tekrarlanan karşılaştırmalar kullanın ve reddedilen dışa aktarımları inceleyin. İş yükü, kaynak profilleri ve belirsizlik için [ölçümlü incelemeye](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-ingest-concurrency.md) bakın.
