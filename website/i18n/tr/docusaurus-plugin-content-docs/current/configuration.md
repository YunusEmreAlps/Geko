# Yapılandırma ve başvuru

Ayarlar, depolama sınırları, gizlilik modları, yükseltmeler, CLI ve JSON API. [Dokümantasyon dizini](README.md).

Yapılandırma dosyası yoksa Geko varsayılan ayarlarla başlar. Özelleştirmek için
[`geko.example.yaml`](https://github.com/YunusEmreAlps/geko/blob/master/geko.example.yaml) dosyasını çalışma
dizinine `geko.yaml` adıyla kopyalayın veya `GEKO_CONFIG` değişkenine bir YAML dosyasının yolunu verin.
Boş olmayan ortam değişkenleri YAML değerlerini geçersiz kılar. Çoğu değişiklik
yeniden başlatma gerektirir. **Settings**, her değerin kaynağını gösterir:
varsayılan, YAML veya ortam.

[Başlangıç ayarları](#startup-settings) · [Canlı ayarlar](#live-settings) ·
[Bağlantı kontrolleri](#check-an-applications-connection) ·
[Depolama](#retention-and-capacity) · [Gizlilik](#privacy) ·
[CLI/API](#cli-and-local-api) · [Yükseltmeler](#upgrade-an-existing-installation)

## Canlı ayarlar {#live-settings}

v0.3.0 sürümünden itibaren yöneticiler, **Settings → Live settings**
altından **Trace link URL** ve **Link name** alanlarını değiştirebilir.
**Save and apply**, değişiklikleri yüklenmiş YAML dosyasına kaydeder; sonraki
trace sayfası isteklerinde bağlantılar yeniden başlatma gerektirmeden güncellenir. Bağlantıyı kapatmak için iki alanı
da temizleyin. URL HTTP(S) olmalı, `{trace_id}` içermeli, URL içinde kullanıcı
kimlik bilgileri barındırmamalı ve 4.096 bayta sığmalıdır; ad 40 baytla sınırlıdır.
Bir URL etkinleştirildiğinde varsayılan ad Tempo olur.

Sahiplik eşlemeleri, Budget raporlama sınırları ve desteklenen işletim ilkeleri de
aşağıda açıklandığı gibi canlı olarak değiştirilebilir. Dinleyici adresleri,
veritabanı yolları, kimlik doğrulama ve erişim ayarları, webhook hedefleri,
Collector kaynakları, Budget etkinleştirmesi ve izlenen öznitelik anahtarları
yapılandırma üzerinden değiştirilir ve yeniden başlatma gerektirir. Token dosyasının yeniden yüklenmesi
bağımsızdır; tema ve kayıtlı görünümler tarayıcıya özeldir.

- Canlı düzenleme, boyutu en fazla 1 MiB olan yapılandırma dosyalarını kabul eder. Daha büyük
  mevcut dosyalar başlangıçta yine yüklenir, ancak dışarıdan düzenleme ve yeniden
  başlatma gerektirir.
- Önceden bir YAML dosyası yüklenmiş olmalıdır. Geko kendiliğinden yapılandırma
  dosyası oluşturmaz. Dosya ve bulunduğu dizin, dosyanın yenisiyle değiştirilmesine izin vermelidir;
  salt okunur örnekler, sembolik bağlantılı yapılandırma dosyaları, kök YAML
  birleştirmeleri ve paylaşılan veya takma adla kullanılan trace bağlantısı skaler değerleri bu
  arayüzden düzenlenemez.
- Boş olmayan `GEKO_TRACE_LINK_URL` / `GEKO_TRACE_LINK_NAME` ilgili alanları kilitler.
  Kilitsiz bir alanı düzenlemek, geçerli ortam değerini asla YAML'a yazmaz.
  Diğer anahtarlar ve yorumlar korunur; YAML biçimlendirmesi değişebilir.
- Kayıt işlemi, yazmadan önce değerleri doğrular; aynı dizindeki geçici dosyayı
  diskle eşitler ve mevcut dosyanın yerine koyar. Windows, hedef ACL'lerini korumak için
  `ReplaceFileW`; Unix ise yeniden adlandırma ve dizin eşitlemesi kullanır.
  Kayıt uygulanmış ancak bir çökme durumunda kalıcı olacağı doğrulanamamışsa dizin
  eşitleme uyarısı gösterilir. Dosyanın değiştirilmesi başarısız olursa canlı
  değerler değişmez.
- Revizyon denetimi, eski sekmelerin daha yeni kayıtların üzerine yazmasını önler.
  Dışarıdan yapılan YAML düzenlemeleri çakışmaya yol açar; bunları yüklemek için
  Geko'yu yeniden başlatın. Otomatik yapılandırma dosyası izleyicisi yoktur.
  Harici düzenleyicideki değişikliklerle arayüzden yapılan kayıtları koordine edin:
  revizyon kontrolleri, aynı kilitleme düzenini kullanmayan bir düzenleyiciyi
  kilitleyemez.
- Aynı kilitleme düzenini kullanan Geko süreçleri `<config file>.lock` kullanır. Çökme bu kilidi
  geride bırakabilir. Eski bir kilidi ancak yapılandırmaya yazan etkin bir süreç olmadığını
  doğruladıktan sonra kaldırın. Docker'da tek dosya bağlamak dosyanın
  değiştirilmesini engelleyebilir; arayüzden kalıcı kayıt gerekiyorsa yazılabilir
  bir yapılandırma dizini bağlayın.
- Viewer/triager hesapları ve salt okunur örnekler düzenleyiciyi/API'yi kullanamaz.
  Yazma işlemleri arayüzün CSRF korumasını kullanır. Denetim kayıtları işlemi yapanı, alan grubunu
  ve sonucu içerir; URL değerlerini, kimlik bilgilerini veya tüm YAML dosyasını içermez.

Yalnızca yöneticilere açık API, güncel durumu, değerlerin kaynaklarını ve revizyonu okumak için
`GET /api/v1/settings/runtime` kullanır. `POST`, desteklenen iki trace bağlantısı
alanını birlikte değiştirir; iki alan ve revizyon zorunludur (boş dizeler bağlantıyı
açıkça devre dışı bırakır):

```json
{
  "revision": "<revision from GET>",
  "trace_link_url": "https://jaeger.example/trace/{trace_id}",
  "trace_link_name": "Jaeger"
}
```

Başarılı yanıt uygulanan durumu içerir. Çakışmalar 409, geçersiz girdi 400,
kalıcı kayıt hataları 503 döndürür; bu hatalarda geçerli ayarlar değişmez.
API hiçbir zaman sunucunun tüm yapılandırmasını döndürmez.

### Canlı Budget raporlama sınırları {#live-budget-reporting-limits}

Budget başlangıçta etkinleştirildiyse **Settings → Budget limits** bölümünden
`default`, `services` ve `cardinality_limit` değerlerini yeniden başlatmadan
değiştirebilirsiniz. Raporlama ilkesinin tamamını YAML olarak kaydedin; belirtilmeyen
sınırlar sınırsız kabul edilir. Kardinalite eşiği belirtilmezse veya sıfırsa
100 kullanılır. Mevcut sayaçlar, oturum kimlikleri, kardinalite parmak izleri ve kalıcı
olarak kaydedilmiş saatlik hacim korunur. Güncel ve geçmiş saatlerin raporları,
span'ler geldiğinde etkin olan sınırları değil, **güncel** raporlama sınırlarını
kullanır. Bu eşikler hiçbir dışa aktarımı reddetmez. `geko budget --server`,
çalışan örneğin güncellenmiş raporlarını bir sonraki isteğinde okur.

Form, en fazla 128 farklı ad alanı/servis kuralını ve 128 KiB YAML'ı destekler.
Negatif olmayan span/bayt sınırlarında sıfır, sınırsız anlamına gelir;
kardinalite eşiği 0–255 aralığındaki değerleri kabul eder. Servis kuralları, o servisin varsayılan
sınırlarının yerini alır. Tekrarlanan kural değişikliklerinden sonra bile izleme,
saatte en fazla 256 servise özel satırla sınırlı kalır. **Other** içinde
sayılmış trafik geriye dönük atanamaz; satır sınırı doluysa yeni yapılandırılan
bir servis sonraki saate kadar **Other** içinde kalabilir. Parmak izleri sürece
özeldir ve kalıcı olarak kaydedilmez.

Budget'ı etkinleştirmek/devre dışı bırakmak ve öznitelik anahtarlarını değiştirmek
yeniden başlatma gerektirmeye devam eder. `history_days`, **Operational settings**
altında düzenlenebilir. Canlı kayıtlar bu ayarları ve ilgisiz YAML'ı korur.
`telemetry_budget` içindeki sabitleyiciler, takma adlar veya birleştirmeler bu
düzenleyiciyi devre dışı bırakır; yapılandırma yüklemesi mevcut YAML yapılarını
desteklemeye devam eder. Kaynak etiketleri, düzenleyici kapalıyken bile yüklenen
değerleri yansıtır. Bu Budget sınırları ortam değişkenleriyle değiştirilemez.

Yöneticiler desteklenen sınırları, değerlerin kaynaklarını ve ortak revizyonu okumak için
`GET /api/v1/settings/budget`, raporlama ilkesini değiştirmek için
`POST /api/v1/settings/budget` kullanır. `limits` nesnesi zorunludur; `{}`,
sınırsız hacmi ve varsayılan kardinalite eşiğini açıkça geri yükler. `enabled`
gibi bilinmeyen alanlar reddedilir. Trace bağlantısı, sahiplik ve Budget
düzenleyicileri revizyon kontrollerini, dosya kilitlemesini, atomik değiştirmeyi,
CSRF korumasını ve ayar değerlerini içermeyen denetim kayıtlarını paylaşır. Herhangi birini
kaydetmek diğerlerindeki eski formları geçersiz kılar. Tam yapılandırma döndürülmez.

```json
{
  "revision": "<revision from GET>",
  "limits": {
    "default": {"spans_per_hour": 100000, "bytes_per_hour": 10485760},
    "services": [
      {"namespace": "storefront", "service": "payments", "spans_per_hour": 50000}
    ],
    "cardinality_limit": 100
  }
}
```

### İşletim ilkeleri: önizleme ve uygulama {#operational-policies-preview-and-apply}

**Settings → Operational settings**, desteklenen şu ilkeleri düzenler:

| Ayar | Ne zaman uygulanır? |
| --- | --- |
| `retention_days` | Bir sonraki dakikalık bakım çalışmasında. Devam eden temizleme, başlangıçta belirlediği zaman eşiğiyle tamamlanır. Sabitlenmiş trace'ler korunur. |
| `max_db_mib`, `on_full` | Yeni dışa aktarımlar ve meta veri yazımları kabul edilirken. Önceden kabul edilen işlerde, kabul anındaki ilke geçerlidir. Sınırı azaltmak veritabanını sıkıştırmaz. |
| `ingest_concurrency` | Yeni kabul girişimlerinde. Sınır azaltılırsa mevcut dışa aktarımlar iptal edilmez, tamamlanmaları beklenir. Bekleyen girişimler, mevcut iki saniyelik kabul süresi içinde artırılan sınırdan yararlanabilir. HTTP, gRPC ve içe aktarımlar aynı kabul mekanizmasını kullanır. |
| `redaction` | Kabul edilen her dışa/içe aktarımda ve sonraki her trace/paket indirmesinde o anki ilke esas alınır. Saklanan kayıtlar yeniden yazılmaz; dolayısıyla geçmiş arayüz/MCP kanıtları ilk saklandıkları biçimde kalır. |
| `telemetry_budget.history_days` | Bir sonraki kontrol noktası çalışmasında ve yeni rapor anlık görüntülerinde. Sıfır, kayıtlı satırları silmeden kontrol noktası kaydını atlar ve kalıcı geçmiş raporlarını gizler; 1–30 için Budget başlangıçta etkin olmalıdır. Etkinleştirildiğinde içinde bulunulan saat için daha önce gözlemlenen sayaçlar kalıcı olarak kaydedilebilir. Süre kısaltılırsa daha eski kontrol noktaları sonraki başarılı kayıtta silinir. |
| `digest` | Bir sonraki bildirim çalışmasında. Değişiklikler, kaçırılan gönderimler için telafi mesajı oluşturmadan bir sonraki haftalık gönderimi yeniden zamanlar. Mevcut hedefler başlangıçta yapılandırılmalıdır. Boş değer özeti devre dışı bırakır. |

Uygulamadan önce **Preview operational changes** seçeneğini kullanın. Önizleme
yapılandırma yazmaz veya veri silmez. Saklama işlemiyle aynı son gözlemlenme zamanı eşiğini
kullanarak o anda silinmeye uygun sabitlenmemiş trace'leri sayar. Geçmiş etkinse
süresi dolan eski Budget kontrol noktalarını da sayar. Ana dosyanın boyutu ve
yeniden kullanılabilir alan gösterilir. Bu sayılar yalnızca o anki durumu
yansıtır; sonraki veri alımı, sabitlemeler veya devam eden bakım nedeniyle değişebilir.

Trace saklama süresini veya kapasitesini azaltırken, reddetme modundan silme moduna
geçerken, maskelemeyi zayıflatırken, Budget geçmişini etkinleştirirken veya etkin
geçmişin saklama süresini kısaltırken onay kutusunu işaretlemeniz gerekir.
Yeni ilke ancak ortak atomik YAML kaydı tamamlandıktan sonra kullanıma alınır.
Eski bir revizyon, ortam değişkeni kilidi veya dosya değiştirme hatası varsa
önceki ilke korunur. Diğer YAML
alanları/yorumları korunur. Ortamdan yönetilen alanlar salt okunurdur ve geçerli
değerleri kayıt sırasında asla YAML'a kopyalanmaz. Desteklenen düzenlemeler,
takma ad kullanılmayan işletim alanları ve Budget alt ağacı gerektirir; kök YAML
birleştirmesi bu düzenlemeleri devre dışı bırakır. Yeni dinleyici veya dosya
izleyicisi oluşturulmaz. İşçi sayıları sabit kalır; kapatılan işler sonraki
çalışmaları atlar ve kapanışta tüm işçilerin tamamlanması beklenir.

Yalnızca yöneticiye açık API, `GET /api/v1/settings/operations`,
`POST /api/v1/settings/operations/preview` ve
`POST /api/v1/settings/operations` kullanır. Önizleme, tam `policy` ve ortak
`revision` alır; uygulama, yukarıdaki etkiler için aynı gövdeye `confirmed: true`
ekler. Bu onayla, silinecek veri miktarını değil ilkenin etkilerini kabul edersiniz.
Mevcut CSRF/erişim kuralları geçerlidir. Denetim kayıtları işlemi yapanı, işlemi ve
sonucu kaydeder; gönderilen ilke değerlerini asla kaydetmez. JSON yanıtları
sırları ve tam yapılandırmayı içermez.

```json
{
  "revision": "<revision from GET>",
  "policy": {
    "retention_days": 7,
    "max_db_mib": 256,
    "ingest_concurrency": 4,
    "on_full": "evict_oldest",
    "redaction": "strict",
    "budget_history_days": 7,
    "digest": "monday 09:00"
  },
  "confirmed": true
}
```

### Canlı sahiplik eşlemeleri {#live-ownership-mappings}

**Settings → Ownership → Owner rules (YAML)**, servis/uygulama eşlemelerini
düzenler. Servis kuralları önceliklidir. **Save ownership**, yeni ve değiştirilemez
kural kümesini kullanıma almadan önce yüklü yapılandırmayı kalıcı olarak kaydeder.
Eşleşen eşlemelere ait yorumlar ve ilgisiz YAML korunur; kaldırılan kurallar silinir. İki grubu da
temizlemek için düzenleyicide `{}` kaydedin. Düzenlemeler en fazla 256 kural ve
128 KiB sahiplik YAML'ı destekler. Adlar en fazla 256 bayt; takım adları en fazla
128 bayt kullanır ve kontrol karakteri içeremez. `owners` içindeki takma adlar,
sabitleyiciler ve birleştirmeler düzenlenemez. Sahiplik alt ağacındaki düzenleme engelleri, diğer koşulları sağlayan trace
bağlantısı düzenleyicisini devre dışı bırakmaz. Trace bağlantısında YAML sabitleyicisi
kullanılması da düzenlenebilir bir sahiplik eşlemesinin değiştirilmesini engellemez.

Çalışan arayüz, HTTP MCP uç noktası ve gelecekteki bildirimler aynı yayımlanmış
sahiplik kaynağını kullanır. Eski veya zaten kuyruğa alınmış bildirimler yeniden
yazılmaz. CLI komutları sonraki çağrıda YAML'ı yeniden yükler. Ayrı çalışan bir
stdio MCP sürecinin kendi başlangıç yapılandırması vardır: kurallarını yeniden
yüklemek için o oturumu yeniden başlatın veya çalışan sunucunun HTTP MCP'sine bağlanın.

Boş olmayan `GEKO_OWNERS`, sahiplik düzenleyicisinin tamamını kilitler; değeri
başka bir düzenleyici tarafından asla YAML'a kopyalanmaz. Sahiplik ve trace
bağlantısı düzenlemeleri aynı revizyonu ve dosya kilidini paylaşır; herhangi
birini kaydetmek diğerindeki eski formları geçersiz kılar. Harici dosya
düzenlemeleri yine Geko'nun yeniden başlatılmasını gerektirir. Yukarıdaki rol,
CSRF, atomik değiştirme ve dosya sistemi kısıtları iki düzenleyici için de geçerlidir.

Yöneticiler sahipliği `GET /api/v1/settings/owners` ile okuyabilir ve eşlemeleri
`POST /api/v1/settings/owners` ile değiştirebilir:

```json
{
  "revision": "<revision from GET>",
  "owners": {
    "services": {"payments": "payments-team"},
    "applications": {"storefront": "web-team"}
  }
}
```

Bu işlem iki eşlemeyi de bütünüyle değiştirir; belirtilmeyen gruplar boşalır.
`owners` nesnesi zorunludur; güncel revizyonla `{ "owners": {} }`, tüm eşlemeleri
açıkça temizler. Geçersiz girdi 400, kilitli bir alan veya yönetici olmayan bir istemci
403, eski revizyon 409, kalıcı kayıt hatası 503 döndürür. Reddedilen yazmalarda
önceki kurallar etkin kalır. Denetim kayıtları `owners` alan grubunu ve sonucu
belirtir; kural adlarını, takım değerlerini veya gönderilen YAML'ı asla içermez.

## Bir uygulamanın bağlantısını kontrol etme {#check-an-applications-connection}

**Connect** sayfasında servisi ve isteğe bağlı uygulama ad alanını seçin, ardından
**Start a 60-second check** seçeneğine tıklayın. Uygulamaya bir istek gönderin ve
SDK'nın toplu gönderim gecikmesinden sonra **Check again** kullanın. Eşleşen,
kabul edilmiş OTLP dışa aktarımları temsili bir ad alanı, ortam, sürüm, çalıştırma
kimliği ve trace bağlantısı gösterir. Her **Check again**, JavaScript olmadan da
yeni bir istek yapar ve ilk gözlemin bitiş zamanını korur. **Start a new 60-second check**
yeni bir pencere başlatır; önceki gözlemi yeniden göstermez.

Gözlemler bellektedir, yeniden başlatmada sıfırlanır ve en fazla 128 kimlik için
ad alanı/servis/ortam başına bir temsili örneği beş dakikaya kadar tutar. Daha
yeni bir dışa aktarım, önceki pencereden bir örneğin yerini alabilir; bu değişim
bildirilir. Bu, gelen tüm verilerin günlüğü veya belirli bir kimlik bilgisinin
kullanıldığına dair kanıt değildir. İçe aktarımlar ve daha eski kayıtlı trace'ler
canlı bağlantı kurulduğunu göstermez. Saklama süresi veya kapasite nedeniyle
silindikten sonra trace bağlantısı kullanılamaz olabilir. Gösterilen çalıştırma
kimlikleri ve sürümler, servisin her span'ine değil temsili örneğe aittir.

Alıcıya ait bilgiler tüm süreci kapsar ve başlangıçtan itibaren birikir; seçilen servis veya
pencereyle sınırlı değildir. Kimlik doğrulama hataları alıcıdan önce gerçekleşir
ve Geko günlüklerinden kontrol edilmelidir. Örnek olmaması uygulamanın boşta
olması, toplu gönderim, örnekleme, farklı bir ad alanı veya yapılandırma sorunu
anlamına gelebilir; Geko bundan SDK'nın bulunmadığı sonucunu çıkarmaz. Hiçbir
dışa aktarıcı uç noktası yoklanmaz ve arka planda gözlem işçisi başlatılmaz.

## Başlangıç ayarları {#startup-settings}

İsteğe bağlı dinleyicilerde açıkça boş bırakılmış `GEKO_GRPC_ADDR`, gRPC'yi
devre dışı bırakır; açıkça boş bırakılmış `GEKO_DASHBOARD_ADDR` ise YAML ayrı
bir adres yapılandırsa bile ortak HTTP dinleyicisini geri getirir.

| YAML anahtarı | Ortam değişkeni | Varsayılan |
| --- | --- | --- |
| `listen_addr` | `GEKO_LISTEN_ADDR` | `127.0.0.1:4318`. Loopback dışındaki dinleyiciler erişim token'ı ve `GEKO_ALLOW_PLAINTEXT=true` gerektirir. |
| — | `GEKO_ACCESS_TOKEN` | Boş. En az 10 farklı karakter içeren, 32–256 ASCII harf, rakam, tire veya alt çizgiden oluşan bir token tüm dinleyicilerde kimlik doğrulamayı etkinleştirir. `openssl rand -hex 32` ile oluşturun. |
| — | `GEKO_INGEST_TOKENS` | Boş. Aynı token kurallarıyla, virgülle ayrılmış `name=token` çiftleri biçiminde yalnızca dışa aktarım token'ları. `GEKO_ACCESS_TOKEN` gerektirir. |
| — | `GEKO_INGEST_APPLICATIONS` | Boş. Veri alım token'larını, virgülle ayrılmış `name=application` çiftleri olarak uygulamalara bağlar. Bkz. [Sunucuda çalıştırma](server.md#run-on-a-server). |
| — | `GEKO_ALLOW_PLAINTEXT` | `false`. Geko TLS sonlandırmaz; TLS proxy arkasında veya güvenilen ağda loopback dışındaki dinleyicilere izin vermek için `true` ayarlayın. |
| `public_url` | `GEKO_PUBLIC_URL` | Boş. OTLP/HTTP dinleyicisinin `https://geko.example.com` gibi dış URL'si; trace uç noktası olarak gösterilir ve bildirim bağlantılarında kullanılır. |
| `trace_link_url` | `GEKO_TRACE_LINK_URL` | Boş. Trace kimliği yerine `{trace_id}` içeren, trace'i başka bir araçta açan bağlantı; örneğin Tempo için Grafana Explore URL'si veya `https://jaeger.example.com/trace/{trace_id}`. Trace sayfalarına **Open in** düğmesi ekler. |
| `trace_link_name` | `GEKO_TRACE_LINK_NAME` | `Tempo`. Bu düğmede gösterilen, en fazla 40 baytlık araç adı. |
| — | `GEKO_READ_TOKENS` | Boş. Arayüz, sorgu API'si ve `/mcp` için virgülle ayrılmış `name=token` çiftleri biçiminde salt okunur token'lar. `GEKO_ACCESS_TOKEN` gerektirir. |
| — | `GEKO_TRIAGE_TOKENS` | Boş. Okuma erişimi yanında hata gruplarını çözebilen, sessize alabilen, yeniden açabilen ve notlarını düzenleyebilen, virgülle ayrılmış `name=token` çiftleri biçiminde token'lar. Okuma ve değerlendirme token adları farklı olmalıdır. `GEKO_ACCESS_TOKEN` gerektirir. |
| — | `GEKO_TOKENS_FILE` | Boş. Değiştiğinde yeniden yüklenen, `access`, `ingest`, `read` ve `triage` token'larını içeren YAML dosyası. Dört token değişkeninin yerini alır. |
| — | `GEKO_PROXY_USER_HEADER` | Boş. oauth2-proxy gibi kimlik doğrulayan bir proxy'nin oturum açmış kullanıcıyı belirttiği başlık. `GEKO_ACCESS_TOKEN` ve `GEKO_PROXY_TRUSTED_IPS` gerektirir. Bkz. [Proxy üzerinden oturum açma](server.md#sign-in-through-a-proxy). |
| — | `GEKO_PROXY_TRUSTED_IPS` | Boş. Bu proxy'nin virgülle ayrılmış IP adresleri veya CIDR önekleri. Diğer adreslerden gelen isteklerde başlık yok sayılır. |
| — | `GEKO_PROXY_ROLES` | Boş. `viewer`, `triager` veya `admin` rolleriyle, virgülle ayrılmış `user=role` çiftleri biçiminde proxy kullanıcı rolleri. Adlar büyük/küçük harf ayrımı olmadan karşılaştırılır. |
| — | `GEKO_PROXY_DEFAULT_ROLE` | `viewer`. `GEKO_PROXY_ROLES` içinde olmayan proxy kullanıcılarının rolü; `none` bu kullanıcıları reddeder. |
| — | `GEKO_AUDIT_LOG` | Boş. Her oturum açma ve değişiklik için bir JSON satırı alan dosya veya standart hata için `-`. Bkz. [Denetim günlüğü](server.md#audit-log). |
| — | `GEKO_WEBHOOK_URL` | Boş. Yeni ve yeniden açılan hata grupları için webhook. |
| — | `GEKO_WEBHOOK_FORMAT` | URL'den çıkarılır: `slack`, `discord`, `ntfy`, diğer durumlarda `json`. |
| — | `GEKO_APPLICATION_WEBHOOKS` | Boş. Virgülle ayrılmış `application=url` çiftleri; her uygulamanın grupları `GEKO_WEBHOOK_URL` yerine kendi webhook'una gider. Bkz. [Bildirimler](investigate.md#notifications). |
| `db_path` | `GEKO_DB_PATH` | İşletim sisteminin kullanıcı yapılandırma dizininde `geko/geko.db` |
| `retention_days` | `GEKO_RETENTION_DAYS` | `7` (1–3650) |
| `dashboard_addr` | `GEKO_DASHBOARD_ADDR` | Boş: HTTP dinleyicisini paylaşır |
| `grpc_addr` | `GEKO_GRPC_ADDR` | Boş: devre dışı; etkinleştirmek için `127.0.0.1:4317` ayarlayın |
| `max_db_mib` | `GEKO_MAX_DB_MIB` | Ana SQLite dosyası için `256` MiB (8–65536) |
| `ingest_concurrency` | `GEKO_INGEST_CONCURRENCY` | OTLP/HTTP ve gRPC genelinde aynı anda çözümlenen `4` dışa aktarım (1–64). Her biri bellekte 4 MiB veri ve span'lerini tutabilir. Fazladan gelen dışa aktarım, boş yer için iki saniyeye kadar bekler; yalnızca yer açılmazsa HTTP 503 ve `Retry-After: 1` ile reddedilir. **Settings** içinde **Receiver busy** retleri görünüyorsa artırın. |
| — | `GEKO_MCP_TRIAGE` | `false`. `/mcp` üzerinde triager veya admin rolündeki istemcilere `set_group_state` sunar. |
| `on_full` | `GEKO_ON_FULL` | `evict_oldest`; en çok span tutan uygulamadan önce silmek için `evict_fair`; kayıtlı trace'leri koruyup HTTP 503 döndürmek için `reject` |
| `redaction` | `GEKO_REDACTION` | `best_effort` veya `strict`. `GEKO_ACCESS_TOKEN` ayarlandığında başkaları da veriyi okuyabildiği için varsayılan `strict` olur. |
| `owners` | `GEKO_OWNERS` | Boş. Gruplardan sorumlu takımlar önce kanıt servisine, ardından uygulamaya göre belirlenir; YAML `services` ve `applications` eşlemeleri alır, değişken ise `service:<name>=<team>` ve `application:<name>=<team>` çiftleri alarak YAML'ın yerini alır. Bkz. [Sahipler](investigate.md#owners). |
| `digest` | `GEKO_DIGEST` | Kapalı. Her webhook'a haftalık özet için `monday 09:00` gibi UTC cinsinden bir hafta günü ve tam saat. `GEKO_WEBHOOK_URL` veya `GEKO_APPLICATION_WEBHOOKS` gerektirir. Bkz. [Haftalık özet](investigate.md#weekly-digest). |
| `read_only` | `GEKO_READ_ONLY` | `false`. Dışa aktarımları, grup değerlendirmelerini, sabitlemeleri, notları, içe aktarımları, uygulama eşlemelerini ve bildirim testlerini HTTP 403 ile reddeder; okuma, arama ve oturum açma çalışmaya devam eder, tüm sayfalar viewer rolünün görünümünü gösterir. `grpc_addr` ile birleştirilemez. `geko serve --read-only` de bu ayarı etkinleştirir. |
| `collector_doctor` | — | `config_file` veya `metrics_url` ayarlanana kadar devre dışı. Bkz. [Collector Doctor](collector-doctor.md). |
| `telemetry_budget` | — | Devre dışı. Saatlik hacim ve kardinaliteyi raporlamak için `enabled: true` ayarlayın. Bkz. [Telemetri Bütçesi](telemetry-budget.md). |

YAML'daki göreli `db_path`, YAML dosyasının dizinine göre çözümlenir.
Göreli `GEKO_DB_PATH`, çalışma dizinine göre çözümlenir.

## Saklama ve kapasite {#retention-and-capacity}

- Geko, başlangıçta ve her dakika, son alınma zamanına göre saklama süresi dolan
  trace'leri bütünüyle siler.
- Boyut sınırında `evict_oldest`, yeni dışa aktarımla aynı işlem içinde en eski
  trace'lerin tamamını kaldırır. Gelen dışa aktarımdaki trace'ler korunur. Dışa aktarım
  yine sığmazsa hiçbir şey silinmez ve Geko, `Retry-After: 30` ile HTTP 503
  döndürür. `reject` bu yanıtı hemen döndürür.
- `evict_fair`, birkaç uygulamanın paylaştığı bir Geko için uygundur: en çok
  kayıtlı span'e sahip uygulamanın veya `service.namespace` olmayan span'lerde
  servisin en eski trace'lerini siler; böylece yoğun bir uygulama diğerlerinin
  geçmişinin silinmesine neden olamaz. Birden fazla uygulamaya yayılan trace bütün olarak
  kaldırılır. O uygulamaya ait tüm trace'ler gelen dışa aktarımdaysa, bunun yerine
  herhangi bir uygulamanın en eski trace'lerini siler.
- Sınırı mevcut dosya boyutunun altına indirirseniz silme işlemi mevcut sayfaları
  yeniden kullanır ve dosyayı büyütmeden gerektiği kadar trace siler. `reject`
  modunda birçok sayfa yeniden kullanılabilir olsa bile fiziksel dosya sınıra
  sığmalıdır. Şema geri doldurmaları dosyayı geçici olarak büyütebilir. Bu durum
  dışa aktarımları engelliyorsa başlangıçta uyarılır; Geko'yu ve diğer veritabanı
  okuyucularını durdurup `geko compact` çalıştırın, sınırı artırın veya silme
  modunu seçin. Yükseltmeler otomatik olarak VACUUM çalıştırmaz.
- Sabitlenmiş trace'ler ne süre aşımıyla ne kapasite nedeniyle silinir ve boyut
  sınırına dahil olmaya devam eder. Silinecek yalnızca sabitlenmiş trace'ler kaldığında,
  bazı sabitlemeleri kaldırana kadar dışa aktarımlar HTTP 503 alır. Sabitleme
  kaldırıldıktan sonra saklama süresinden eski bir trace bir dakika içinde kaldırılır.
- Grup notları, hata kaydı bağlantıları, değerlendirme durumları ve sabitlemeler aynı sınıra
  dahildir ve başlangıçtan sonraki ilk dışa aktarımdan önce de dışa aktarım gibi
  kontrol edilir. Dosya doluysa ve yeniden kullanılabilir sayfa yoksa bunlardan
  birini ayarlamak aynı kapasite hatasıyla başarısız olur; notu temizleme veya
  grubu yeniden açma işlemleri bu sınıra takılmaz. Notlar ve durumlar, grubun
  kayıtlı trace'i olduğu sürece ve grup saklama süresi boyunca hiç trace almayana kadar
  korunur; böylece çözülmüş veya sessize alınmış bir grup, trace'leri kapasite nedeniyle
  silinmiş olsa bile tekrar oluştuğunda durumunu korur.
- WAL ve paylaşılan bellek dosyaları sınırın dışında yer kullanır. Ana dosyayı
  küçültmek için sunucuyu durdurup `geko compact` çalıştırın. `geko doctor`,
  her dosyanın boyutunu ve yeniden kullanılabilir sayfaları raporlar.

**Settings → Storage → By application**, kapasite nedeniyle yapılan silmelerin
kalıcı sayılarını da raporlar. Bir trace, silindiği anda önce ad alanı, ardından trace
ataması, ardından servis eşlemesi kullanılarak kapsadığı her uygulama için bir
kez sayılır. Uygulamalar arası toplamlar genel trace sayısını aşabilir. Saklama
süresi nedeniyle silinenler sayılmaz ve daha sonraki kural değişiklikleri
geçmiş kayıpları yeniden etiketlemez. Kayıp yaşayan uygulamalar, son kayıtlı
span'lerinin süresi dolduktan sonra bile görünür kalır.

Bu dökümde, her biri en fazla 512 UTF-8 baytı olan en fazla 512 uygulama etiketi izlenir.
Ek veya fazla büyük etiketler, meta verilerin trace'lere ayrılan alanın tamamını tüketmemesi için
ayrı ve görünür bir **overflow membership** sayacında birikir. Genel silinen trace
sayacı eksiksiz kalır. Boş uygulama adları (**No application**) taşma sayacından ayrı tutulur.
Şema 18 öncesindeki kayıplar, uygulama dökümü kurtarılamayan önceki genel
silmeler olarak gösterilir.

## Gizlilik {#privacy}

Telemetri saklanmadan veya dizine eklenmeden önce filtrelenir.

- **`best_effort` (erişim token'ı olmadan varsayılan):** izin listesi servis,
  kapsam, HTTP yöntemi, rota, `url.path` ve `db.*`/`rpc.*` işlem özniteliklerini
  tutar. Başlıklar, çerezler, istek ve yanıt gövdeleri, tam URL'ler ve özel
  öznitelikler atılır. Tanınabilir kimlik bilgisi veya veri yükü desenine uyan
  değer `[redacted]` ile değiştirilir. E-posta adresleri, ödeme kartı numaraları
  (Luhn kontrolü), IBAN'lar (mod-97 kontrolü) ve T.C. kimlik numaraları
  (TCKN kontrol basamakları), mesajın geri kalanı okunabilir kalsın diye
  bulundukları yerde `[email]`, `[card]`, `[iban]` ve `[tckn]` olarak maskelenir.
  Kart maskelemesi, ilk basamağı 2 ile 6 arasında olan 13–19 basamaklı sayıları kapsar;
  bu biçimdeki ilgisiz sayıların da yaklaşık onda biri kontrolü geçerek
  maskelenir. Maskelenen değeri aramak onu bulmaz.
  İstisna mesajları 1.024 baytla, yığın izleri 32 KiB ile sınırlıdır.
  Bir desene uymayan metin yine de hassas veri içerebilir; bu nedenle sırları
  telemetrinizden uzak tutun.
- **`strict` (erişim token'ı ile varsayılan):** yeni span'lerde istisna
  bilgisi olarak yalnızca tür ve mesajın SHA-256 özeti saklanır. Yığın izleri, durum açıklamaları ve
  ek `url`, `db`, `rpc` öznitelikleri atılır. Arama; türü, özgün mesajın tam
  halini veya onaltılık özetin tamamını eşleştirir. Arama terimleri URL'de
  görünür; mesajı tarayıcı geçmişinden uzak tutmak için özetle arayın.

Mod değişikliği kayıtlı span'leri yeniden yazmaz. Yeni dışa/içe aktarımlarda o anki
ilke esas alınır; gelecekteki trace/paket indirmeleri güncel dışa aktarım maskeleme
ilkesini yeniden uygular. Geçmiş arayüz ve MCP okumaları saklanan kanıtlarını
korur. Ayrıntılar için bkz. [Mimari](https://github.com/YunusEmreAlps/geko/blob/master/docs/architecture.md).

Özel bir span özniteliğini tam değeriyle aramak için `GEKO_SEARCH_ATTRIBUTES`
değişkenini `order.id,tenant.id` gibi virgülle ayrılmış bir listeye,
`GEKO_ATTRIBUTE_SEARCH_KEY` değişkenini ise 64 onaltılık karakter olarak
kodlanmış rastgele üretilmiş 32 baytlık anahtara ayarlayın. Örneğin
`openssl rand -hex 32` ile oluşturun. Geko, öznitelik adıyla onun dize veya
tamsayı değerinin HMAC-SHA-256 özetini saklar. **All traces** içinde
**Search a protected attribute** seçeneğini açın, adı seçin ve özgün değeri girin.
Değer istek gövdesinde gönderilir, sonuç URL'si ise özeti taşır. Bu forma erişimde
arayüzün erişim kuralları geçerlidir.

Bu değerler için ayrılmış span öznitelikleri kullanın. Başka alanlara kopyalanan
değerler o alanların maskeleme kurallarına tabi kalır. Mevcut span'ler etkilenmez,
maskelenmiş OTLP indirmeleri özetleri içermez ve anahtarı değiştirmek önceki
özetlerin özgün değerleriyle aranmasını olanaksız kılar.

## CLI ve yerel API {#cli-and-local-api}

Collector işlem hatlarını ve iç metriklerini analiz etmek için
[Collector Doctor](collector-doctor.md), kabul edilen span hacmini ve öznitelik
kardinalitesini izlemek için [Telemetri Bütçesi](telemetry-budget.md) sayfalarına bakın.

| Komut | Amaç |
| --- | --- |
| `geko serve` | Alıcıyı ve arayüzü başlatır. Dinlemeye başlayınca `GET /healthz`, veritabanı yanıt verince `GET /readyz` 204 döndürür. İkisi de token gerektirmez. `--open`, Geko dinlemeye başlayınca arayüzü tarayıcıda açar; `--read-only`, `read_only` ayarlar. |
| `geko demo` | Geçici veritabanına yedi servisten altı saatlik yapay trace ekler, her iki saniyede bir yenisini eklemeyi sürdürür, bunları sunar ve arayüzü açar. Durduğunda veri silinir. Hiçbir yapılandırma okumaz. `--listen` adresi seçer (varsayılan: boş bir loopback portu); `--no-open` tarayıcıyı açmaz ve `--read-only` salt okunur yapar. Loopback dışındaki adres, demoyu istemci başına saniyede 10 istekle herkese salt okunur sunar; bkz. [Herkese açık demo](server.md#public-demo). |
| `geko doctor` | SQLite bütünlüğünü, depolama boyutlarını ve yapılandırılmış tüm portların boş olduğunu kontrol eder. |
| `geko doctor --collector` | Geko YAML'ında yapılandırılan Collector kaynaklarını kontrol eder. Kaynakları doğrudan vermek için `--collector-config`, `--collector-metrics` veya `--metrics-file` kullanın. |
| `geko budget` | Çalışan örneğin güncel UTC saatine ait raporu gösterir. `--previous`, `--json` ve `--server` destekler. |
| `geko failures --json` | Betikler ve kodlama ajanları için yerel veritabanından veya `--server` ile sunucudan hataların bir sayfasını JSON olarak yazdırır. Bkz. [Kodlama araçlarından trace okuma](agents.md). |
| `geko mcp` | MCP istemcisine stdio üzerinden salt okunur inceleme araçları sunar. `geko serve` bunları `/mcp` üzerinde de sunar. |
| `geko compact` | Ana veritabanı dosyasındaki boş alanı geri kazanır (önce sunucuyu durdurun). Başka süreç dosyayı hâlâ açık tutuyorsa dosyayı küçültmeden bırakmak yerine bunu bildirir. |
| `geko backup <file>` | Sunucu çalışırken veritabanının tutarlı kopyasını yeni dosyaya yazar. |
| `geko run -- <command>` | Dışa aktarıcıları Geko'ya yönlendirerek bir komut çalıştırır, ardından bu çalıştırmaya ait hataları listeler. Bkz. [Test çalıştırmasını kontrol etme](agents.md#check-a-test-run). |
| `geko version` | Derleme bilgilerini yazdırır. |
| `geko compare-runs --baseline ID_FILE_OR_PACKAGE --candidate ID_FILE_OR_PACKAGE` | Kimlikler, anlık görüntü dosyaları veya doğrulanmış paket dizinlerinden gözlemlenen çalıştırma gruplarını yerelde veya `--server` ile karşılaştırır; `--json` yapılandırılmış sonuç döndürür. v0.3.0 ve sonrasında; bkz. [İki çalıştırmayı karşılaştırma](agents.md#compare-two-runs). |
| `geko evidence preview\|pack\|inspect --from DIR` | Çevrimdışı çalıştırma raporu paketi hazırlar veya doğrular; pack için `--out NEW_DIR` gerekir. v0.3.0 ve sonrasında; bkz. [Çevrimdışı kanıt paketleri](evidence.md). |

Arayüzdeki verilere, arayüz dinleyicisi üzerinden JSON olarak da erişilebilir.
`dashboard_addr` ayarlanmadığında bu, ortak HTTP dinleyicisidir:

| Uç nokta | Döndürdüğü |
| --- | --- |
| `GET /api/v1/failures` | Hata kanıtı içeren trace'lerden bir sayfa |
| `GET /api/v1/traces/{trace_id}` | Trace özeti ve span'lerinden bir sayfa |
| `GET /api/v1/budget` | Etkinse saatlik telemetri raporu. Önceki UTC saati için `previous=true` verin. |

Hata ve trace uç noktaları `limit` (1–100, varsayılan 50) ve `cursor` kabul eder.
Devam etmek için yanıttaki `next_cursor` değerini `cursor` olarak verin.
`/api/v1/failures` şu filtreleri kabul eder:

| Parametre | Eşleştirdiği |
| --- | --- |
| `application` | O uygulamanın span'lerini içeren trace'ler için `group:<name>` veya `ungrouped` |
| `service` | Giriş span'inin servisi veya tek bir giriş span'i yoksa birincil kanıt servisi |
| `evidence_service` | Kanıt içeren herhangi bir span'in servisi |
| `status` | Giriş span'inin HTTP durumu |
| `q` | En fazla 4.096 bayt: trace kimliği öneki veya işlem, servis, istisna mesajı ya da türünde büyük/küçük harf ayrımı yapmayan bir alt dize. Ayrıca tam istisna özeti veya strict modunda özgün mesajın tam hali. |
| `from`, `to` | RFC 3339 biçiminde son alınma zamanı. `from` dahildir, `to` dahil değildir. |
| `pinned` | Yalnızca sabitlenmiş trace'ler için `true` |

Sabitlenmiş trace'lerin özetleri, `pinned_at` ve `pinned_by` içeren `pin` alanını kapsar.

## Mevcut kurulumu yükseltme {#upgrade-an-existing-installation}

Geko çalışırken de kullanılabilen `geko backup <new-file>` ile SQLite veritabanını
yedekleyin veya Geko'yu durdurup dosyayı yanında kalan `-wal` dosyasıyla birlikte
kopyalayın. Veritabanı yolu **Settings** içinde ve `geko doctor` çıktısında
gösterilir. Yeni çalıştırılabilir dosyayı `geko serve` ve aynı yapılandırmayla
başlatın. Geko başlangıçta veritabanı şemasını günceller, trace özetlerini ve servis
üyeliğini mevcut span'lerden türetir. Büyük veritabanlarında başlangıç daha uzun
sürebilir ve dosya yaklaşık %15–25 büyüyebilir. Veritabanı bundan sonra
`max_db_mib` sınırını aşarsa Geko başlangıçta uyarı yazdırır; `on_full: reject`
kullanırken sınırı artırın, aksi halde dışa aktarımlar reddedilir. Şema
yükseltmesinden sonra eski çalıştırılabilir dosyaya dönmek için başlatmadan
önce yükseltme öncesi yedeği geri yükleyin.

Yükseltmenin kendisi için disk alanı planlayın. 400.000 trace içeren 455 MB'lık şema
15 veritabanını şema 20'ye yükseltme bir Windows iş istasyonunda 20 saniye sürdü
ve en yüksek noktada özgün boyutun 1,43 katını gerektirdi: ana dosya %21 büyüdü,
WAL ise ek %21 tuttu. Yedeğe ek olarak veritabanı boyutunun en az yarısı kadar
boş alan tutun. Sonrasında dosyanın yaklaşık onda biri yeniden kullanılabilir
sayfalardır; geri kazanmak için Geko'yu durdurup `geko compact` çalıştırın.
Bkz. [ölçüm](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-23-upgrade-schema15-20.json).

Tüm şema geçişleri tek veritabanı işlemi içinde yürütülür. Sürecin durdurulması veya diskin dolması
nedeniyle yükseltme kesilirse veritabanı önceki şemasında kalır ve veriler
bozulmaz: alan açıp Geko'yu yeniden başlatın. Veritabanını okuyan başka bir süreç
yükseltmeyi engellemez; ancak `geko compact`, o okuyucu kapanana kadar WAL'ı
kısaltamaz.

### Saklanan ek öznitelikler {#additional-captured-attributes}

`attribute_retention`, YAML listeleri kullanarak ek resource/scope/span/event/link
özniteliklerinin tam adlarıyla saklanmasını sağlar. Bu bir başlangıç ayarıdır;
strict modu bu ek öznitelikleri yok sayar ve korunan span araması yalnızca HMAC kullanmaya
devam eder. Bilinen kimlik bilgisi/veri yükü anahtarları ve joker karakterler
reddedilir. Desteklenen skaler türleri, konum başına sınırları ve tam bir örneği
görmek için [yakalama ilkesi ve sınırları](connect.md#captured-opentelemetry-context)
sayfasına bakın.
