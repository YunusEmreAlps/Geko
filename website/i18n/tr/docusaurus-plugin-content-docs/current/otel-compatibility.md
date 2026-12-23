# Resmî OpenTelemetry dışa aktarıcı uyumluluk kontrolleri

`scripts/otel-compatibility.py`, gerçek resmî SDK dışa aktarıcılarını kullanır ve SDK kapatıldıktan sonra saklanan trace'leri Geko'nun kimlik doğrulamalı API'si üzerinden kontrol eder. Bir trace kimliğinin yazdırılması yeterli değildir: matrisin her hücresi kabul edilmiş iki trace, hata kanıtı içermeyen sağlıklı bir istek, yığın izi içeren bir istisna, servis ve ad alanı, ortam, sürüm ve çalıştırma kimliği üretmelidir. Hatalar API'si, o hücrenin benzersiz çalıştırma kimliği için tam olarak bir hata döndürmelidir.

Alınan her span'de ayrıca `otel.present=true` bulunmalıdır. Go SDK test düzeneği iki bağımsız trace oluşturur ve başarısız trace'ten başarılı trace'e gerçek bir span bağlantısı ekler. İstisna olmayan bir `retry` olayı, int64 `retry.attempt=9007199254740993` ve çift duyarlıklı `retry.delay_ms=1.0` taşır. Test düzeneği saklanan bağlantı kimliklerini ve olay değerlerini kontrol eder, ardından OTLP JSON indirir ve tam `intValue` dizgesini ve `doubleValue` türlerini zorunlu tutar. Bu, doğrudan yol ve iki Collector yolu için de çalışır. Raporlar Geko'nun sürümünü ve çalıştırılabilir dosyasının SHA-256 değerini, Collector kullanıldığında da onun sürümünü ve çalıştırılabilir dosyasının SHA-256 değerini içerir.

| SDK test düzeneği | HTTP protobuf | HTTP JSON | gRPC |
| --- | --- | --- | --- |
| Node.js | Evet | Evet | Evet |
| Python | Evet | Denenmedi | Evet |
| Java | Evet | Denenmedi | Evet |
| .NET | Evet | Denenmedi | Evet |
| Go | Evet | Denenmedi | Evet |

Tablo, test düzeneklerinde doğrulanan yetenekleri gösterir; tüm SDK'ların her OTLP kodlamasını desteklediği iddiası değildir. Node, resmî protobuf, JSON veya gRPC dışa aktarıcı paketini seçer. Python, resmî HTTP veya gRPC dışa aktarıcısını seçer. Java ve .NET, gerçek SDK örneklerini ve bunların ortam yapılandırmasını yeniden kullanır. Go, test tamamlandığında sonlanan bir HTTP protobuf/gRPC SDK test düzeneği kullanır ve 8080 portundaki etkileşimli örneği hiçbir zaman başlatmaz. `examples/otlp-json` altındaki elle oluşturulmuş yük örnekleri, resmî SDK uyumluluk kanıtı sayılmaz.

## Yeniden üretin {#reproduce}

Geko'yu ve Java/.NET örneklerini [SDK örneklerinde](https://github.com/YunusEmreAlps/geko/blob/master/examples/sdk/README.md) açıklandığı gibi derleyin, ardından ek dışa aktarıcıları kurun:

```sh
go build -o bin/geko ./cmd/geko
npm ci --prefix scripts/otel-sdk --ignore-scripts --no-audit --no-fund
python -m pip install -r examples/sdk/python/requirements.txt opentelemetry-exporter-otlp-proto-grpc==1.45.2
python scripts/otel-compatibility.py --binary bin/geko --report dist/otel-direct.json
```

Bir alt küme için `--languages node python` ve/veya `--protocols http/protobuf` kullanın. `--python`, `--node`, `--java`, `--dotnet` ve `--go`, çalışma zamanlarının çalıştırılabilir dosyalarını seçer. Windows'ta `bin/geko.exe` ve sanal ortamınızın Python çalıştırılabilir dosyasını kullanın. Desteklenmeyen hücreler kapsam dışı bırakılır; desteklenen hiçbir hücrenin seçilmemesi hatadır.

Test düzeneği devralınmış `GEKO_*`/`OTEL_*` değişkenlerini kaldırır, geçici kimlik bilgileri ve çalıştırma kimlikleri üretir, kullanılmayan yerel geri döngü portları ayırır ve geçici bir veritabanı kullanır. Yalnızca kendi başlattığı alt süreçleri sonlandırır. Mevcut bir Geko'ya bağlanmaz, genel çalışma zamanı yapılandırmasını değiştirmez veya bağımlılık indirmez. Yığın izlerini doğrulamak için sentetik veriler, bilinen kalıplara göre maskeleme yapan `best_effort` modunda saklanır.

## Resmî Collector üzerinden geçiş {#official-collector-hop}

Resmî bir `otelcol` çalıştırılabilir dosyası indirin ve mutlak yolunu verin:

```sh
python scripts/otel-compatibility.py --binary bin/geko --collector /path/to/otelcol --report dist/otel-collector-http.json
python scripts/otel-compatibility.py --binary bin/geko --collector /path/to/otelcol --collector-export grpc --report dist/otel-collector-grpc.json
```

Test düzeneği Collector'ı yalıtılmış HTTP ve gRPC yerel geri döngü alıcılarıyla başlatır. Collector, verileri geçici bir yetkilendirme başlığı kullanarak Geko'ya iletir. İlk komut, her SDK girdi protokolünü Collector HTTP protobuf çıktısı üzerinden doğrular; ikincisi Collector gRPC çıktısını doğrular. Geçici yapılandırma ve kimlik bilgileri, alt süreçler durduktan sonra silinir. Raporlar kimlik bilgisi içermez. Dışa aktarım yeniden denemeleri ve API yoklaması sınırlıdır.

[Uyumluluk iş akışı](https://github.com/YunusEmreAlps/geko/blob/master/.github/workflows/otel-compatibility.yml), on bir hücrenin tamamını doğrudan, Collector HTTP ve Collector gRPC yolları için ayrı ayrı çalıştırır (33 hücre). Collector 0.166.0, sürüm sağlama toplamı doğrulanarak resmî sürümünden indirilir. İş akışı elle başlatmayı destekler; bu dosyanın oluşturulmuş olması, barındırılan ortamda iş akışının başlatıldığı veya başarıyla çalıştığı anlamına gelmez.

[2026-11-27 yerel sonuçları](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-otel-compatibility.json), gözlemlenen hücreleri, Geko ve Collector çalıştırılabilir dosyalarının tam sağlama toplamlarını kaydeder. Bu kanıt o yerel çalıştırmayı tanımlar; barındırılan Linux iş akışı sonuçları, iş akışı gerçekten çalıştığında ayrıca kaydedilir.

Resmî başvurular: [JavaScript dışa aktarıcıları](https://opentelemetry.io/docs/languages/js/exporters/), [Go dışa aktarıcıları](https://opentelemetry.io/docs/languages/go/exporters/), [Collector sürümleri](https://github.com/open-telemetry/opentelemetry-collector-releases/releases).

## Kaydedilmiş yerel doğrulama — 2026-11-27 {#recorded-local-validation--2026-11-27}

[Makine tarafından okunabilir sonuçlar](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-otel-compatibility.json), Windows/amd64 üzerinde 30 başarılı hücre ve kabul edilmiş 60 trace kaydeder: onu doğrudan, onu Collector HTTP çıktısı ve onu Collector gRPC çıktısı üzerinden. Alınan her span meta veri yakalandığını bildirmiştir. Go SDK test düzeneği ayrıca farklı trace'ler arasında gerçek bir bağlantıyı ve istisna olmayan yeniden deneme olayını, 2^53'ten büyük bir tamsayıyı ve tam sayı değerli bir çift duyarlıklı sayıyı API'de saklanan veriler ve indirilen OTLP yükü üzerinden doğrulamıştır.

Kayıt Geko/Collector sürümlerini ve çalıştırılabilir dosyaların karmalarını içerir; resmî Collector 0.166.0 arşivinin sağlama toplamı doğrulanmıştır. Barındırılan hiçbir iş akışı çalıştırılmamıştır. Denenmeyen matris hücreleri başarılı sayılmak yerine açıkça listelenir.

## Go gRPC için ek doğrulama — 2026-11-27 {#go-grpc-follow-through--2026-11-27}

Test tamamlandığında sonlanan Go test düzeneği, resmî HTTP protobuf veya gRPC dışa aktarıcısını `OTEL_EXPORTER_OTLP_TRACES_PROTOCOL` değerinden seçer; bu yoksa önce `OTEL_EXPORTER_OTLP_PROTOCOL`, sonra HTTP protobuf kullanılır. Desteklenmeyen kodlamalar açıkça hata verir. Her iki dışa aktarıcı standart uç nokta, TLS ve başlık ortam yapılandırmalarını kullanır; güvensiz bağlantıyı zorlayan koşulsuz bir ayar eklenmez. gRPC dışa aktarıcısı, mevcut SDK sürümüyle eşleşen v1.47.0'a sabitlenmiştir.

```sh
python scripts/otel-compatibility.py --binary bin/geko --languages go --protocols grpc
```

Genişletilmiş matris yol başına on bir, toplamda 33 hücre içerir. Yukarıdaki önceki 30 hücrelik kayıt geçmişe ait kanıt olarak kalır. [Ek doğrulama kaydı](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-otel-compatibility-grpc.json), karması kaydedilmiş çalıştırılabilir dosyayla yapılan testlerde 33 hücrenin başarılı olduğunu ve 66 trace'in kabul edildiğini gösterir. Altı Go protokol/yol hücresinin tamamı bağlantı/olay/sayısal tür kontrollerinden geçmiştir. Python/Java/.NET/Go HTTP JSON hücreleri denenmemiştir; bu düzenekler tarafından desteklendikleri varsayılmaz. Ortam yapılandırmasının anlamı için [resmî Go gRPC dışa aktarıcısına](https://pkg.go.dev/go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc@v1.47.0) bakın.


## Gerçek Kafka mesajlaşma testi {#real-kafka-messaging-pilot}

Depo kopyasından çalıştırılan Kafka testi, bağımsız bir broker ve iki ayrı Node.js
uygulaması başlatır. KafkaJS gerçek mesaj gönderip alır; resmi OpenTelemetry
SDK'ları, uygulamada açıkça oluşturulan span'leri geçici ve token korumalı Geko'ya
gönderir. Mesaj içeriği test verisidir. Mevcut service-map örneği ise ayrı bir
sentetik topoloji örneği olarak kalır.

Gereksinimler: çalışan Docker, Node ≥22.15 ve Python ≥3.10. Repo kökünden Node
örneğinin sabitlenmiş bağımlılıklarını kurup Geko'yu derleyin. Komutlarda Unix
dosya adı kullanılır; Windows'ta derleme ve çalıştırmada `bin/geko.exe` kullanın.

```sh
go build -o bin/geko ./cmd/geko
cd examples/sdk/node
npm ci --ignore-scripts
cd ../../..
python scripts/test-kafka-pilot.py
python scripts/smoke-kafka.py --binary bin/geko --output dist/kafka-pilot/report.json
```

Test kendi yerel broker/konteynerini, geçici veritabanını ve alt süreçlerini
oluşturur. Aynı trace'te parent context aktarımını, ayrı bir root trace başlatan
consumer'ın üreticiye verdiği tam Span Link'i, hata kanıtını, haritadaki kapsam
bildirimlerini ve inceleme öncesi SDK flush işlemini doğrular. Producer onayındaki
partition/offset çifti, consumer'ın okuduğu değerlerle eşleşmelidir; strict exception
parmak izi de mesajın tam SHA-256 hash'iyle karşılaştırılır. Çalışma sırasında
strict moda geçiş eski hedef etiketlerini gizler; ikinci bir gerçek mesaj
alışverişi strict veri yakalamayı test eder. Mesaj gövdelerinin saklanan API
kanıtında bulunmadığı da kontrol edilir. Best-effort aşamasında
`strict_capture_verified`, bu kontrol o aşamaya uygulanmadığı için `null` olur.

Yerelde doğrulanan birleşim: Apache Kafka **3.9.1**, KafkaJS **2.2.4**, resmi
Node SDK **0.301.2**, core **3.1.1**, API **1.10.0**, Windows/amd64 üzerinde
Node **22.21.1** ve Docker içinde Linux broker. Raporda gerçek broker digest'i,
binary hash'i, SDK resource sürümü ve test trace kimlikleri yer alır. Bunlar
uyumluluk testi için sabitlenmiş sürümlerdir; üretim ortamı güncelleme politikası
değildir. Test, uygulama içinde açıkça oluşturulan span'leri kapsar;
auto-instrumentation eklentileri ve diğer client/broker sürümleri ayrıca denenmelidir.

**kafka-integration** CI işi Ubuntu üzerinde Node 24 kullanır ve hassas veri
içermeyen test raporunu saklar. Yerel testin geçmesi, GitHub'daki işin çalıştığı
anlamına gelmez. Testin tamamı `examples/sdk/node/kafka-producer.mjs`,
`kafka-consumer.mjs` ve `scripts/smoke-kafka.py` dosyalarındadır. Yalnızca testin
kendi konteyneri kaldırılır; mevcut broker'lara ve Geko örneklerine dokunulmaz.
Yerel Docker soketi/pipe bağlantısı gerekir; temizlemeden önce konteyner sahipliği
doğrulanır. Temizleme hatası testi başarısız kılar ve zaman aşımında da raporlanır.
Ön kontroller başarısız olduğunda eski başarılı raporun üzerine yeni durum yazılır.
