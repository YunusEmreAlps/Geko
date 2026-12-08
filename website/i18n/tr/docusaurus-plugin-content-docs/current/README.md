---
slug: /
---

# Geko dokümantasyonu

Yayımlanan site: [geko-docs.netlify.app](https://geko-docs.netlify.app/tr/).
[Ajan rehberi](agents.md), kodlama ajanlarının kurulumunu ve test çalıştırma
akışlarını anlatır. Bu klasör, sitenin Türkçe Markdown kaynağıdır.

Önce [hızlı başlangıcı](getting-started.md) izleyin, ardından yapacağınız işe uygun
rehberi seçin. Tarihli bir doğrulama kaydında aksi belirtilmedikçe örnekler ve
ekran görüntüleri sentetik veri kullanır. Ekran görüntülerindeki uygulama arayüzü
İngilizcedir; rehberlerdeki İngilizce kontrol adları uygulamadaki adlarla aynıdır.

## Geko'yu kullanın {#use-geko}

| İş | Rehber |
| --- | --- |
| İlk trace'i gönderin veya ulaşmayan bir trace'i araştırın | [Uygulamanızı bağlayın](connect.md) |
| İstisnaları bulun, span'leri inceleyin ve istekleri karşılaştırın | [Bir hatayı inceleyin](investigate.md) |
| Projeleri, ad alanlarını ve ortamları ayırın | [Birden fazla uygulamayı gruplayın](investigate.md#group-multiple-applications) |
| Portları, saklama süresini, kapasiteyi veya gizliliği ayarlayın | [Yapılandırma ve başvuru](configuration.md) |
| Docker, uzaktan erişim, token veya ters proxy kullanın | [Geko'yu bir ekip için çalıştırın](server.md) |
| Bir kodlama ajanına okuma erişimi verin veya test çalışmasını inceleyin | [Kodlama ajanları ve test çalışmaları](agents.md) |
| Kaydedilmiş kanıtı paylaşın veya çevrimdışı karşılaştırın | [Çevrimdışı kanıt paketleri](evidence.md) |
| Collector veri işleme hatlarını ve dahili metriklerini inceleyin | [Collector Doctor](collector-doctor.md) |
| Hacmi, servis bütçelerini ve öznitelik kardinalitesini inceleyin | [Telemetry Budget](telemetry-budget.md) |

## Örnekler {#examples}

- [Go checkout](https://github.com/YunusEmreAlps/geko/blob/master/examples/go/README.md): izleme kodu eklenmiş HTTP başarı, hata ve yeniden deneme senaryoları.
- [Resmî SDK örnekleri](https://github.com/YunusEmreAlps/geko/blob/master/examples/sdk/README.md): dışa aktarıcıyı açıkça kapatan Node.js, Python, Java ve .NET örnekleri.
- [Service map](https://github.com/YunusEmreAlps/geko/blob/master/examples/service-map/README.md): beş servisi kapsayan sentetik bir trace.
- [OTLP/HTTP JSON](https://github.com/YunusEmreAlps/geko/blob/master/examples/otlp-json/README.md): standart kütüphanelerle sentetik bir trace gönderme.
- [Ajanla inceleme örneği](agent-walkthrough.md): kasıtlı bir Go hatası, kaydedilmiş MCP kanıtı, kaynak kod düzeltmesi ve tekrarlanan çalıştırmaların karşılaştırılması.

## Kaynak koddan derlenen ve yayımlanan sürümler {#source-builds-and-releases}

Bu rehberler güncel kaynak kodunu anlatır. Kaynakta bulunan bir özellik kurulu
sürümünüzde bulunmayabilir. [CHANGELOG.md](https://github.com/YunusEmreAlps/geko/blob/master/CHANGELOG.md),
**Unreleased** değişikliklerini etiketlenmiş sürümlerden ayırır. Kurulu Geko
sürümünü öğrenmek için `geko version` çalıştırın. Yayımlanan sürümleri çalıştırmak
için Go kurulu olması gerekmez.

Yalnızca kaynakta bulunan özellikler için [go.mod](https://github.com/YunusEmreAlps/geko/blob/master/go.mod)
dosyasındaki Go sürümünü kullanın, deponun kök dizininde derleyin ve oluşan çalıştırılabilir dosyayı doğrudan çağırın:

```sh
go build -o bin/geko ./cmd/geko
./bin/geko version
```

Windows'ta `go build -o bin/geko.exe ./cmd/geko` ve `./bin/geko.exe` kullanın.
Çalıştırma karşılaştırmaları, çevrimdışı kanıt komutları ve rehberlerde yalnızca kaynakta
bulunduğu belirtilen akışlar, belgelenmiş v0.2.0 referans sürümünde yoktur. Yeni
kaynak rehberini eski bir çalıştırılabilir dosya veya Action etiketiyle karıştırmayın. Arayüz
dosyaları çalıştırılabilir dosyaya gömülüdür; değişiklikten sonra yeniden derleyip başlatın.

## Bakım ve doğrulama {#maintain-and-validate}

| Konu | Başvuru |
| --- | --- |
| Dahili veri akışı, depolama ve gizlilik | [Mimari](https://github.com/YunusEmreAlps/geko/blob/master/docs/architecture.md) |
| Desteklenen protokoller, SDK'lar ve veri yakalama sınırları | [OpenTelemetry uyumluluğu](otel-compatibility.md) |
| Paket yayımlama ve snapshot doğrulamasını anlama | [Sürüm yayımlama](https://github.com/YunusEmreAlps/geko/blob/master/docs/releasing.md) |
| Tamamlanan işler, sonraki aşamalar ve dış bağımlılıklar | [Yol haritası](https://github.com/YunusEmreAlps/geko/blob/master/docs/roadmap.md) |
| Karşılaştırma yöntemi ve benchmark yorumlama | [Rakip araştırması](https://github.com/YunusEmreAlps/geko/blob/master/docs/competitive-research.md) |
| Kaydedilmiş platform kapsamı | [Yayımlanan sürüm doğrulaması](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-release-validation.md) |

`benchmarks/` altındaki dosyalar tarihli ölçüm ve doğrulama kayıtlarıdır; güncel
kurulum talimatı veya performans garantisi değildir. Yerel kaynak, yerel sürüm arşivindeki
çalıştırılabilir dosya, barındırılan CI ve yayımlanmış sürüm kontrolleri birbirinden farklıdır.
Ajan incelemeleri ve sentetik test verileri, gerçek proje veya katılımcı
gözlemlerinin yerini tutmaz. Sonuçları aktarırken bu ayrımları koruyun.
