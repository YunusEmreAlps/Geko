# Başlangıç

Geko, OpenTelemetry trace'lerini alır, SQLite'a kaydeder ve hata kanıtından
başlayarak inceleme yapmanıza yardımcı olur. Tek bir çalıştırılabilir dosya olarak
çalışır. Bu site geliştirilmekte olan kaynak kodu anlatır; `geko version` ile
kurulu Geko sürümünü öğrenin ve yeni komutları denemeden önce
kullanılabilirlik notlarını okuyun.

## Yayımlanmış bir sürümü kurun {#install-a-release}

[GitHub Releases](https://github.com/YunusEmreAlps/geko/releases) üzerinden
işletim sisteminize ve mimarinize uygun arşivi indirin. Aynı sürümün
`checksums.txt` dosyasıyla doğrulayın, arşivi açın ve çalıştırılabilir dosyayı başlatın. Sürüm
arşivleri için Go gerekmez. Alternatif olarak sağlama toplamını doğrulayan betikleri kullanın:

```sh
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/YunusEmreAlps/geko/master/scripts/install.sh | sh
```

```powershell
# Windows PowerShell
irm https://raw.githubusercontent.com/YunusEmreAlps/geko/master/scripts/install.ps1 | iex
```

Betikler belirli bir sürümü seçmek için `GEKO_VERSION` değişkenini kabul eder.
Scoop, Homebrew ve Go ile kurulum için
[depodaki kurulum tablosuna](https://github.com/YunusEmreAlps/geko#install) bakın.
Docker için [token korumalı kurulumu](server.md#docker-with-a-token) izleyin.

## Demoyu keşfedin {#explore-the-demo}

```sh
geko version
geko demo
```

Demo, tarayıcınızda geçici ve sentetik bir veri kümesi açar.
**Traces → Error groups** üzerinden bir grup seçip kanıt span'ini inceleyin.
Demo durdurulduğunda geçici veritabanı silinir. Kendi trace'leriniz için normal
sunucu modunu kullanın:

```sh
geko serve --open
```

Geko arayüzü ve HTTP alıcısı varsayılan olarak aynı
[http://127.0.0.1:4318](http://127.0.0.1:4318) adresini paylaşır. Uygulamanız
8080 gibi kendi portunda çalışmaya devam eder. İzleme kodu eklenmiş uygulamanın
dışa aktarıcısında HTTP uç noktasını açıkça belirtin, ardından bir istek üretin:

```sh
export OTEL_SERVICE_NAME=orders-api
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=http/protobuf
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:4318/v1/traces
```

Bu değişkenler mevcut bir SDK'yı yapılandırır; uygulamaya izleme kodu eklemez.
PowerShell, gRPC, teslimat kontrolleri ve bulunamayan trace ID'leri için
[Uygulamanızı bağlayın](connect.md) rehberini izleyin. Kısa ömürlü dışa aktarıcıların
bekleyen verilerini uygulama kapanmadan önce gönderin.

## Bir isteği inceleyin {#investigate-a-request}

1. İstisna, HTTP 5xx veya span hata kanıtı için **Failures** sayfasını açın.
2. Bir trace açıp kanıt span'ini seçin; servis haritasını ve span zaman çizelgesini inceleyin.
3. Başarılı bir trace için **Traces → All traces → Go to trace ID** kullanın.

Gruplama, karşılaştırma ve hata değerlendirmesi için [inceleme rehberini](investigate.md)
okuyun. Başarılı bir yanıtın altında istisna içeren bir alt span bulunabilir;
gözlenen hata kanıtı ve isteğin sonucu ayrı gösterilir.

## Geliştirilmekte olan kaynak kodu derleyin {#build-the-development-checkout}

[go.mod](https://github.com/YunusEmreAlps/geko/blob/master/go.mod) içindeki Go
sürümünü kullanın:

```sh
git clone https://github.com/YunusEmreAlps/geko.git
cd geko
go run ./cmd/geko demo
```

Sonraki komutlarda deponun kök dizininde `geko` yerine `go run ./cmd/geko` kullanın veya
`go build -o bin/geko ./cmd/geko` ile derleyip `./bin/geko` çağırın. Windows'ta
`go build -o bin/geko.exe ./cmd/geko` ile derleyip `./bin/geko.exe` çağırın.
Arayüz dosyaları çalıştırılabilir dosyaya gömülüdür; düzenledikten sonra yeniden derleyip
başlatın. Kaynaktaki yeni özellikler
[v0.2.0 sürümünün belgelerinden](https://github.com/YunusEmreAlps/geko/tree/v0.2.0/docs)
farklı olabilir.
