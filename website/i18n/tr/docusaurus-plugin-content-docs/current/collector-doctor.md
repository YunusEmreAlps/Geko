# Collector tanılaması

`geko doctor`, Geko'nun SQLite veritabanını ve dinleyici adreslerini kontrol eder. Bir OpenTelemetry Collector'ı incelemek için kullanılacak yapılandırmayı veya metrik kaynağını açıkça seçin.

```sh
geko doctor --collector-config collector.yaml
geko doctor --collector-metrics http://127.0.0.1:8888/metrics --sample 5s
geko doctor --collector-config collector.yaml --metrics-file after.prom --baseline before.prom --json
```

Yapılandırma kontrolü, işlem hatlarındaki alıcı, işleyici, dışa aktarıcı ve bağlayıcı başvurularını izler. Eksik veya yinelenen bileşenleri, etkin olmayan bileşenleri, eksik işlem hattı aşamalarını, bellek sınırlayıcısının sırasını ve dışa aktarıcıda arabelleğe almanın veya yeniden denemenin açıkça kapatılmasını işaretler. Collector'ınız birden fazla dosyayı birleştiriyor veya yapılandırma sağlayıcılarından değer alıyorsa bu işlemlerden sonra elde edilen YAML dosyasını verin. Bileşen seçenekleri ve sinyal desteği için Collector dağıtımının kendi `validate` komutunu kullanın.

Metrik kontrolü Prometheus metin biçimini kabul eder. Tek ölçüm, birikimli hata sayılarını bildirir. İki ölçüm alındığında eşleşen serilerin sayaçları karşılaştırılır; sıfırlanan veya kimliği değişen sayaçlar atlanır. Kuyruk baskısı son ölçüme dayanır. Reddedilme, kuyruğa ekleme başarısızlığı ve gönderme başarısızlığı sayaçları farklı aşamaları tanımlar. Başarısız bir gönderim, sonraki bir denemenin de başarısız olduğu anlamına gelmez. Eşleşen boyut ve kapasite serileri mevcutsa %80 veya daha yüksek kuyruk kullanımı işaretlenir. Rapor bir hata bulgusu içeriyorsa komut sıfırdan farklı bir çıkış kodu döndürür. Uyarılar ve bilgi amaçlı bulgular da raporda görünür.

Rapora Geko arayüzündeki **Settings → Receiver** bölümünden erişmek için `geko.yaml` dosyasına kaynaklardan birini veya ikisini ekleyin:

```yaml
collector_doctor:
  config_file: collector.yaml
  metrics_url: http://127.0.0.1:8888/metrics
```

Göreli yollar Geko YAML dosyasının dizinine göre çözümlenir. Arayüz yalnızca burada yapılandırılan kaynakları okur. **Refresh** tek bir metrik ölçümü alır. Bir metrik URL'si yapılandırılmışsa **Compare 5s samples** iki ölçüm alır ve sayaçlardaki artışları bildirir. **Current snapshot** birikimli sayaçları yeniden gösterir. `geko doctor --collector` aynı kaynakları kullanır. Girdi, kaynak başına 2 MiB ile sınırlandırılır. Raporlar bileşen kimliklerini ve metrik sayılarını içerir; yapılandırma değerleri ve serbest biçimli metrik etiketleri çıkarılır.

Collector tarafındaki seçenekler için [Collector yapılandırmasına](https://opentelemetry.io/docs/collector/configuration/) ve [Collector iç telemetrisine](https://opentelemetry.io/docs/collector/internal-telemetry/) bakın.

## Bağlantı kontrolüne dönün {#return-to-a-connection-check}

v0.2.0 sonrasında kaynak koddan derlenen sürümlerde **Collector Doctor**, **Connect → Delivery diagnostics** bölümünden açıldığında bağlantı kontrolüne dönmek için doğrulanan yerel bilgileri korur. **Refresh** ve ölçüm karşılaştırması bu bilgileri silmez. **Back to connection check**, servis/uygulama, protokol, yapılandırılmış token adı ve gözlem başlangıcını geri yükler. Eski bir gözlemin süresi mevcut kontrol penceresi kurallarına göre dolabilir; gerekirse yenisini başlatın. **Connect**, yalnızca son istenen raporun zamanını, kaynak kapsamını ve hata/uyarı sayılarını gösterir; ham bulguları veya kaynaklara ait kimlik bilgilerini hiçbir zaman göstermez. Bu bölüm kendi başına Collector'a istek göndermez. Her kaynağın kapsamı ve sınırlamaları için [teslimat kanıtlarına](connect.md#follow-delivery-evidence) bakın.

## Doğrulama kapsamı {#validation-coverage}

JSON raporları `coverage.config` (`not_requested`, `unavailable`, `static_wiring` veya `partial_unresolved`), `coverage.metrics` ve kapsam dışı kontrollerin açık bir listesini içerir. Arayüz aynı kaynak kapsamını gösterir. Yapılandırmanın başarıyla ayrıştırılması yalnızca bileşenler arasındaki bağlantı düzenini doğrular. Bileşen şemaları, kullanılan dağıtımda kurulu bileşenler, sinyal uyumluluğu ve uçtan uca teslimat bu kontrolün dışındadır. Metrik durumu, Collector telemetrisinin tamamını değil, yalnızca desteklenen tanılama serilerini kapsar.

Çözümlenmemiş `${...}` sağlayıcı/ortam başvuruları ve `$NAME` yerleştirmeleri; değişken adları, sağlayıcı yolları veya değerleri gösterilmeden işaretlenir. Geko varsayılan olarak ortam değişkenlerini çözümlemez, dosya tabanlı veya uzak sağlayıcılardan veri almaz, Collector komutlarını yürütmez veya birden fazla yapılandırma dosyasını birleştirmez. Güvendiğiniz Collector iş akışını kullanarak çözümleyip birleştirin, ardından elde edilen tek YAML eşlemesini inceleyin. Birden fazla YAML belgesi reddedilir. Başarısız gönderim sayacı başarısız denemeleri kaydeder; yeniden denemeler başarılı olabilir. Reddedilmeler ve kuyruk hataları için de kalıcı kayıp sonucuna varmadan önce veriyi gönderen taraftaki yeniden denemelere ilişkin kanıt gerekir.

## Kendi Collector çalıştırılabilir dosyanızla isteğe bağlı doğrulama {#optional-validation-with-your-collector-binary}

```sh
geko doctor --collector-config collector.yaml --collector-binary /path/to/otelcol --json
```

`--collector-binary`, CLI'ın güvendiğiniz bu yerel çalıştırılabilir dosyayı `validate --config <absolute selected file>` olarak çalıştırmasına açıkça izin verir. Geko hiçbir zaman PATH içinde arama yapmaz, kabuk kullanmaz, çalıştırılabilir dosya indirmez veya bu adımı arayüzden başlatmaz. Çalıştırılabilir dosya, çağıran sürecin ortamını devralır ve yapılandırılmış sağlayıcılarını çözümleyebilir; yalnızca güvendiğiniz bir çalıştırılabilir dosya ve yapılandırma seçin. Uzak UNC çalıştırılabilir dosya yolları reddedilir. Bu işlem, seçilen dağıtımın yapılandırmasını desteklenen bileşen seçenekleriyle birlikte doğrular; işlem hatlarını başlatmaz.

Sürecin beş saniyelik zaman aşımı vardır; doğrulama hataları kimlik bilgileri içerebileceğinden stdout/stderr atılır ve raporlara hiçbir zaman eklenmez. Yalnızca sıfır çıkış kodu `coverage.config: runtime_validated` üretir. Başarısızlık veya zaman aşımı bir hata bulgusu ve `runtime_validation_failed` üretir; hassas hata ayrıntıları için Collector'ınızın kendi `validate` komutunu yerelde kullanın. Doğrulama başarılı olsa bile çalışan işlem hattının davranışı veya hedefe bağlantısı kontrol edilmiş olmaz; uçtan uca teslimat ya da kayıp kanıtlanmış sayılmaz. Yapılandırma için yalnızca en fazla 2 MiB boyutunda normal dosyalar kabul edilir.
