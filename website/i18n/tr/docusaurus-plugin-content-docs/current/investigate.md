# Bir hatayı inceleyin

Bir hata bulun, trace'ini inceleyin ve yinelenen hataları değerlendirin. [Dokümantasyon dizini](README.md).

1. **Hatayı bulun.** **Failures** listesini uygulama, istek (giriş) servisi,
   kanıt servisi, HTTP durumu, zaman aralığı veya arama metnine göre filtreleyin.
   **Overview** son 24 saati özetler. Başarılı olanlar dahil saklanan herhangi bir
   trace'i açmak için kimliğini kenar çubuğundaki **Go to trace ID** alanına yapıştırın
   (`/` tuşuna basın). Başarılı ve başarısız istekleri aynı filtrelerle birlikte
   incelemek için **All traces** bölümünü açın.
2. **Kanıtı açın.** Bir işlem seçtiğinizde kanıt span'ine gidilir. **Evidence**,
   istisna olayı, HTTP 5xx veya açık bir hata durumu içeren tüm span'leri listeler.
3. **Çağrıları takip edin.** **Service map**, bu trace'te gözlemlenen üst ve alt
   span'ler arasındaki çağrıları gösterir; **Span waterfall** başlangıç zamanlarını
   ve süreleri karşılaştırır.
   **Span details**, saklanan öznitelikleri, olayları ve yığın izlerini gösterir.

## Sık kullandığınız proje görünümlerini kaydedin {#save-recurring-project-views}

v0.3.0 sürümünden itibaren **All traces**, **Failures** veya
**Error groups** bölümlerindeki filtrelerin altında **Saved views** bölümünü açın.
Uygulama/servis/zaman filtrelerinizi uygulayın, bir ad girin ve **Save current view**
seçeneğini seçin. En fazla 12 görünüm kaydedilebilir; adlar en fazla 64 karakter
olabilir. Aynı adı yeniden kullanmak (büyük/küçük harf ayrımı olmadan) mevcut
görünümün yerini alır. **Remove** bir görünümü siler; **Clear local data** bu yerel
çalışma alanını kaldırır.

Görünümler uygulamayı, istek/kanıt servisini, zaman aralığını, HTTP durumunu,
sabitlemeleri ve hata grubu görünümünü/durumunu saklar. Metin aramalarını, korunan
öznitelik özetlerini, çalıştırma kimliklerini, tekil grup kimliklerini, sayfalamayı
ve trace içeriklerini içermezler. Dışarıda bırakılan bu filtrelerden biri etkinse görünümü
yeniden açmak daha geniş bir sonuç kümesi gösterebilir. Kaydetmeden önce filtreleri
uygulayın: henüz uygulanmamış form değişiklikleri kaydedilmez.

Bir görünümü kaydettikten veya son incelemeleri etkinleştirdikten sonra
**Overview → Resume last view** en son liste bağlamına döner. Yalnızca
tıklandığında açılır; Geko kendiliğinden başka sayfaya yönlendirmez veya proje filtrelerini
sessizce uygulamaz. Göreli zaman aralıkları yeniden değerlendirilir; dolayısıyla
**Last hour** en son bir saati göstermeye devam eder.

**Remember recent investigations** isteğe bağlıdır ve varsayılan olarak kapalıdır.
Etkinleştirildiğinde işlem adları, istisnalar veya span içerikleri olmadan en fazla
20 benzersiz trace kimliğini ve ziyaret zamanını saklar. 30 günden eski kayıtlar çalışma
alanına bir sonraki ziyarette kaldırılır. Bir trace'te başka bir span seçmek o trace'in tek
kaydını günceller. Bulunamayan bir trace'i açmak onu listeye eklemez; kayıtlı bir trace'in
süresi daha sonra dolarsa veya trace depodan çıkarılırsa bağlantısı, bulunamayan trace'ler
için mevcut tanılama adımlarını gösterir. Seçeneği kapatmak son incelemeler listesini temizler. **Clear recent
investigations** seçeneği etkin tutar ancak kayıtlarını temizler.

Tercihler, bu site için kullandığınız tarayıcıda saklanır ve oturum açan kimliğe
ve role göre ayrılır; sunucuya veya tarayıcılar arasında eşitlenmezler. Bu tercihler
tarayıcıda kullanım kolaylığı sağlar; erişim yetkilerini belirlemez. Paylaşılan bir bilgisayarda ayrı
tarayıcı profilleri kullanın. Oturumu kapatmak tercihleri silmez; **Clear local data**
veya tarayıcının site verisi ayarları bunları kaldırır. Aynı URL'de sunucu/veritabanı
değişikliği eski proje bağlantılarının kalmasına yol açabilir. Açılan her trace'te mevcut
erişim denetimleri geçerli olmaya devam eder. JavaScript veya tarayıcı depolaması
kullanılamıyorsa normal, sunucuda oluşturulan filtreler ve trace araması çalışmaya devam eder.

## Bağımlılık işlemlerini inceleyin {#inspect-dependency-operations}

v0.3.0 sürümünden itibaren **Service map**, kaydedilmiş veritabanı,
cache, dış HTTP/RPC ve mesajlaşma işlemlerini de gösterir. PostgreSQL/Redis
çağrıları mevcut DB özniteliklerinden sınıflandırılabilir. Kafka aktiviteleri için
mesajlaşma sistemi ve işlem türünün saklanmış olması gerekir.
[İsteğe bağlı yakalama anahtarları](connect.md#capture-dependency-labels), Geko'nun
yeniden başlatılmasını gerektirir ve yalnızca sonradan gelen span'leri etkiler.

Bağımlılık düğümü **tek bir gözlemlenmiş işlemi** temsil eder; keşfedilmiş sunucu
veya küme değildir. Adres ya da topic etiketleri aynı olsa da işlemler ayrı kalır.
CLIENT span'in uzaktaki SERVER çocuğu gözlemlenmişse, aynı çağrı için ek bağımlılık
düğümü oluşturulmaz; mevcut servis bağlantısı kullanılır. Tanınmayan veya çelişen
protokol alanlarında genel aktivite gösterilir. İşlem adından protokol çıkarılmaz.

Düz oklar kayıtlı parent/child ilişkilerini, noktalı oklar bağımlılık gözlemlerini
gösterir. Uzun kesikli çizgiler açık **Span Link korelasyonudur**; bunlardan
nedensellik yönü çıkarılmaz. Parent ilişkisi ve Span Link örtüşüyorsa tek bağlantı
üzerinde belirtilir; parent sayısı ikiye katlanmaz. Topic eşleşmesi mesajın teslim
edildiğini kanıtlamaz. Snapshot dışında kalan link hedefleri **Span details**
bölümünden açılabilir; harita diğer trace'leri kendiliğinden yüklemez.

Düğümü seçerek dayandığı span'i açabilirsiniz. **Service and dependency list** ve
**Relationships and evidence**, JavaScript kapalıyken de açıklamalar ve normal
bağlantılar sunar. Sayılar gözlemlenen span'leri veya adı belirtilen ilişki
kanıtlarını ifade eder; istek, mesaj, benzersiz sunucu veya broker sağlığı sayısı
değildir. Hata işareti, işlemin hata kanıtıdır; altyapının çöktüğü anlamına gelmez.
Çağıran servislerin ortamlarını birleştirmek, bağımlılığın ortamını belirlemez.

Harita ilk 500 span ile sınırlıdır. En fazla 128 bağımlılık düğümü, 256 Span Link
ilişkisi, ilişki başına sekiz kanıt bağlantısı ve toplam 1.000 kenar gösterilir.
Atlama bildirimleri gözlem, link adayı veya kanıt bağlantısı sayısını belirtir;
gizlenen benzersiz kaynak sayısını vermez. Snapshot'ta bulunmayan link hedefleri
ayrıca belirtilir; aynı düğüme veya kendine dönen linkler span ayrıntılarında kalır.
Hedef etiketleri, saklanmış fakat doğrulanmamış metindir. Strict mod, eski
best-effort kayıtlarındakiler dahil bu etiketleri gizler; kayıtları silmez.
Tekrarlanan bağlantı verisini sınırlamak için, URL kodlamasından sonra dönüş yolu
256 baytı aşan sonuç filtreleri haritadaki kanıt bağlantılarına eklenmez. Bu durum
bir bildirimle açıklanır; asıl **Back to results** bağlantısı tam filtreyi korur.

## İnceleme bağlamını koruyun {#keep-investigation-context}

**Back to results**, trace'i açtığınız uygulamayı, zaman aralığını, filtreleri, grubu
ve sayfayı korur. **Expand span details**, uzun yığın izlerine çalışma alanının tam
genişliğini verir; **Use split view**, span zaman çizelgesini ve haritayı
inceleyicinin yanına geri getirir. Üst span'e, diğer span'lere ve sayfalara giden
bağlantılar görünüm modunu korur.

Bir trace kimliği bulunamazsa sayfanın alıcı, **Connect** ve saklama denetimlerini
kullanın. Eksik kimlik tek başına trace'in hiç ulaşmadığını, örneklemeyle elendiğini,
başka bir Geko örneğine ait olduğunu veya depolama politikası nedeniyle kaldırıldığını göstermez.

Mağaza örneğinde `POST /checkout` HTTP 503 döndürür. Harita envanter ve ödeme
servislerine yapılan çağrıları gösterir; ağ geçidi zaman aşımını görmek için
`payment.authorize` işlemini açın.

![Ödeme zaman aşımı kanıtı, servis haritası ve seçili span ayrıntıları içeren çevrimiçi mağaza ödeme trace'i](../../../../../docs/images/trace.jpg)

Ekran görüntülerinde uygulamanın İngilizce arayüzü korunmuştur.

Harita, servis örneklerini uygulama, ad alanı, servis adı ve dağıtım ortamına göre gruplar.
**Merge environments**, aynı servisin ortamlarını birleştirir. En fazla 500 span
okur ve kısmi sonuçları işaretler; kanıt listesi ve span zaman çizelgesi, trace'in tamamını sayfalar
halinde gösterir.

## Gözlemlenen span zamanlamasını inceleyin {#inspect-observed-span-timing}

v0.3.0 sürümünden itibaren **Span details** içindeki
**Observed timing** bölümünü açın. Bu açılır bölüm başlangıçta kapalıdır ve
JavaScript olmadan da çalışır. Ek sorgu çalıştırmadan veya arka planda veri toplamadan,
haritayla aynı saklanan anlık görüntüdeki en fazla 500 span'i kullanır.

- **Covered by direct children**, doğrudan alt span'lerin kaydedilmiş zaman
  aralıklarının birleşimidir. Paralel çağrılar iki kez sayılmaz; alt span'lerin
  altındaki span'ler tekrar eklenmez.
- **Child overlap**, en az iki doğrudan alt span'in etkin olduğu süredir. Kapsanan sürenin
  bir parçasıdır; toplam geçen süreye ayrıca eklenmez.
- **Without observed child coverage**, seçili span'in kaydedilen süresinden bu
  birleşimin çıkarılmasıyla bulunur. Bu, herhangi bir işleme atfedilmeyen duvar
  saati süresidir. Ölçülmüş CPU süresini, yalnızca bu span'in kendi işlemlerinde
  geçen süreyi veya kilit süresini göstermez; uygulamanın işlem yaptığını da kanıtlamaz.

Süresi kaydedilmiş en uzun beş doğrudan alt span, sonuç filtrelerini ve görünüm modunu
koruyarak ayrıntı sayfalarına bağlanır. Eksik üst span'ler belirtilir.
Kısmi topoloji, geçersiz zaman damgaları, üst span döngüleri veya üst span'in
dışına taşan alt span aralıkları, aralık toplamlarının gösterilmesini engeller;
kaydedilen alt span süreleri yine de incelenebilir. Örnekleme, eksik izleme kodu,
span bağlantıları ve daha sonra gelen veriler nedeniyle bu görünüm ne tüm iş yükünü
kapsar ne de nedensel bir kritik yol sunar. İstemci yük testi gecikmesi ile sunucu
span süresi farklı ölçümler olmaya devam eder.

Uzun süren alt span'ler kaydedilen span türünü de gösterir; CLIENT span'lerinde saklanan
anlamsal öznitelik bunu destekliyorsa HTTP/veritabanı/RPC etiketi gösterilir. Gerekçe,
öznitelik anahtarını belirtir, değerini asla belirtmez. Güncel ve eski DB/RPC
anahtarları desteklenir; işlem adları, tek başına HTTP durumu ve kaynak etiketleri,
istemci protokolünü tahmin etmek için kullanılmaz. Eksik veya çelişen işaretleyiciler,
durumu açıklayan bir gerekçeyle **Client** olarak kalır. Katı maskeleme, kullanılabilir
işaretleyici sayısını azaltabilir. Üretici/tüketici etiketleri eşzamanlı çağrı
davranışını değil, span türünü tanımlar.

## Birden fazla uygulamayı gruplayın {#group-multiple-applications}

Her biri servisine `api` adını verse bile birden fazla uygulama aynı Geko'yu
paylaşabilir. Örneğin `OTEL_RESOURCE_ATTRIBUTES=service.namespace=Storefront`
aracılığıyla her uygulama için `service.namespace` ayarlayın; her ad alanı bir
**Application** filtresine dönüşür.

Ad alanı olmadan dışa aktarılan span'ler için kenar çubuğundaki **Applications**
bölümünü açın:

| Durum | Yapılacak işlem |
| --- | --- |
| Eski bir `report-importer` servisi hiçbir zaman ad alanı ayarlamıyor | Servis adını tam olarak `Reporting` uygulamasına eşleyin. Kural, ad alanı olmayan geçmiş ve gelecekteki span'lere uygulanır. |
| İki uygulama da ad alanı olmadan `api` dışa aktarmış ve bir zaman aralığında hangisinin etkin olduğunu biliyorsunuz | İlgili UTC aralığıyla ve `api` ile daraltarak **Assign historical traces** seçeneğini kullanın. Aralık, Geko'nun her trace'i en son aldığı zamana göre eşleşir. |

![Eski servis eşlemesi ve geçmiş trace'leri atamak için UTC alanları bulunan Applications ekranı](../../../../../docs/images/applications.jpg)

<details>
<summary>Öncelik ve uç durumlar</summary>

- Açıkça belirtilmiş bir `service.namespace` her zaman önceliklidir. Bu yoksa
  geçmiş trace ataması servis eşlemesinden önce gelir. Atamayı temizlemek eşlemeyi
  veya **Ungrouped** durumunu geri getirir.
- İki uygulamaya yayılan bir trace her iki filtre altında da görünür. Ayrıntı
  sayfası her zaman trace'in tamamını gösterir.
- Her iki uygulama aynı zaman aralığında aynı servis adıyla trace gönderdiyse,
  aralığı daha fazla daraltamıyorsanız o aralığı atamasız bırakın.
- Geçmiş atamaları toplu işlemler halinde kaydedilir. Kesintiye uğrayan bir
  güncellemeyi sürdürmek için aynı aralığı, servisi ve uygulamayı gönderin.
  **Discard progress**, tamamlanmış toplu işlemleri korur.
- Bir trace, toplu işlemi çalışmadan önce yeni bir span alırsa son alınma zamanı
  aralığın dışına çıkabilir ve trace atlanır.

</details>

Ekibiniz Grafana Tempo veya Jaeger'a da trace gönderiyorsa `trace_link_url`
ayarlayın; her trace sayfasına aynı trace kimliği için **Open in Tempo** düğmesi eklenir.
Bkz. [Yapılandırma](configuration.md).

Hata kanıtı ve tek bir giriş span'i olan bir trace için **Compare with success**
seçeneğini seçin. Geko aynı uygulama, ad alanı, servis, işlem ve ortam için HTTP 2xx
giriş span'i bulunan ve hata kanıtı içermeyen, en son alınan trace'i seçer. Karşılaştırma
her iki isteğin süresini, aradaki farkı, span sayılarını ve her trace'e bir bağlantıyı gösterir.

v0.3.0 sürümünden itibaren karşılaştırma sayfası ayrıca
**Successful trace ID → Compare selected trace** seçeneğini sunar. **All traces**
bölümünü açın, uygun bir başarılı istek bulun ve 32 karakterlik kimliğini yapıştırın.
Seçilen trace otomatik seçilen referans trace'ten daha eski olabilir; servis sürümleri farklı olabilir.
Aynı uygunluk kuralları geçerlidir: HTTP 2xx durumlu tek bir kök sunucu span'i,
referans trace'in hiçbir yerinde hata kanıtı bulunmaması ve giriş işlemi/servisi/uygulaması/
ad alanı/ortamının eşleşmesi. Karşılaştırılan başarısız trace'te hata kanıtı ve tek bir giriş span'i bulunmalıdır.

Sayfa **Selected reference** etiketini açıkça gösterir. Uygun olmayan ve artık
saklanmayan kimlikler, seçimi düzenlenebilir bırakır ve karşılanmayan gereklilikleri
açıklar; Geko sessizce başka bir trace kullanmaz. **Use automatic match**, açıkça seçilen
referansı kaldırır ve saklanan en son eşleşen başarılı trace'e döner. Sonuçlara dönüş
bağlamı korunur. Bu, standart bir GET formudur ve JavaScript olmadan çalışır. URL
`baseline=<trace ID>` taşır; iki trace'i de sabitlemeden, kopyalamadan veya değiştirmeden
saklanan verileri okur. Mevcut CLI/MCP otomatik karşılaştırma çağrıları mevcut
davranışlarını korur.

İki trace'in özeti, uygunluk bilgileri ve sınırlandırılmış span verileri tek bir
veritabanı anlık görüntüsünden okunur. Sonraki bir dışa aktarım, saklama veya eşleme
değişikliği sonraki karşılaştırmayı değiştirebilir. Tek bir başarılı örnek istatistiksel
bir performans referansı veya kod değişikliğinin bir hatayı düzelttiğinin kanıtı
değildir; bunun için tekrarlanabilir çalıştırmaları karşılaştırın.

Giriş span'inin doğrudan alt span kapsamını, örtüşmesini ve herhangi bir işleme
atfedilmeyen duvar saati süresini karşılaştırmak için **Observed timing comparison**
bölümünü açın. Her taraf kendi saklanan span sayısını ve sayfanın geri kalanıyla aynı
sınırlandırılmış anlık görüntüyü kullanır. Başarısız trace'in kısmen yüklenmesi, tamamen yüklenen
referans trace'in kaydedilmiş aralıklarını gizlemez. Eski sürümlerde konum bilgilerinin eksik olması,
yüklenen kümenin dışındaki bir giriş veya geçersiz zamanlama, o tarafın toplamlarını
kullanılamaz hale getirir. Bu açılır bölüm JavaScript olmadan çalışır. İstemci
yük testi yüzdeliklerini, CPU süresini veya nedensel bir tanıyı değil, iki örneği karşılaştırır.

**Span operation differences** ayrıca uygulama, ad alanı, servis, ortam, işlem ve
span türüne göre çağrı sayılarını, kanıt sayılarını ve toplam gözlemlenen span
sürelerini karşılaştırır. Yinelenen çağrılar bire bir eşleştirilmez, gruplanır;
alt çağrıları da kapsayan süreler örtüşebilir ve bir neden belirlemez. Her iki taraf tek bir
veritabanı anlık görüntüsünden gelir. İnceleme her trace için ilk 500 span ve kanıt
grupları önce gelecek şekilde ilk 100 işlem grubuyla sınırlıdır. Dışarıda bırakılan
span'ler veya gruplar belirtilir; "gözlemlenmedi" ifadesi yokluğun kanıtı değildir.

Bir zaman aralığında kaydedilen iki `service.version` değerini karşılaştırmak için
kenar çubuğundaki **Regressions** bölümünü açın. Geko giriş span'lerini uygulama,
ad alanı, servis, işlem ve ortama göre eşleştirir. Tablo, her sürümde en az 10 ilgili
örnek bulunması koşuluyla hata kanıtı oranındaki en az 5 yüzde puanlık veya ortalama
istek süresindeki en az %20'lik artışları işaretler. Bu eşikler gözlemlenen trace'lerdeki
değişiklikleri vurgular.

Sürüm/servis alanları ve arayüzdeki **Compare runs** alanları, yakın zamanda saklanan
telemetriden öneriler sunar. Örneklem 1.000 trace, 10.000 span ve liste başına
100 değerle sınırlıdır; eski veya örneklenmemiş değerleri dışarıda bırakabilir.
Önerilmeyen, bildiğiniz bir sürümü veya çalıştırma kimliğini yazın ya da yapıştırın.
Çalıştırma etiketleri, o çalıştırmadaki her servisi değil, saklanan temsili bir servis
bağlamını tanımlar. Ek bir sürüm/çalıştırma dizini veya geçmiş deposu oluşturulmaz.

Seçili bir span'de kaydedilmiş istisna yığın izi varsa tanınan bir dosyayı ve satırı
açmak için **Open source in VS Code** bölümünü genişletin. Bağlantılar servisin
kaydettiği mutlak yolları kullanır; dolayısıyla bu yollar VS Code'un çalıştığı
makinede çözümlenebilmelidir. Göreli çerçeveler ve eşleşmeyen biçimler yığın izi
metni olarak görünmeye devam eder.

## Hata grupları ve canlı güncellemeler {#error-groups-and-live-updates}

Yinelenen hataları trace sayıları ve ilk/son alınma zamanlarıyla görmek için
**Failures** içinde **Error groups** seçeneğini seçin. Gözlemlenen hata özeti ve
eşleşen trace'ler için trace sayısına, kanıt span'ini hemen incelemek için **Latest example**
seçeneğine tıklayın. Özet, isteğin HTTP sonuçlarını kanıt span'inin durumundan
ayırır ve en son eşleşen span'e bağlanır. Uygulama, servis, arama ve zaman filtreleri
hem özete hem trace listesine uygulanır.

Bir grubu özetinden değerlendirin: **Resolve**, tekrar eşleşen bir trace alınana kadar
grubu gizler; ardından grup **Reopened** işaretiyle açık listeye döner. **Mute** grubu
kalıcı olarak gizler ve bildirimlerini durdurur. Görünüm değiştiricinin yanındaki
**Open**, **Resolved** ve **Muted** her durumu listeler. Açık listeye son ziyaretinizden
bu yana ilk kez alınan gruplar o tarayıcıda **New** olarak işaretlenir. Bir grup, kayıtlı
trace'i olduğu sürece değerlendirme durumunu korur; Geko bu durumu ancak grup saklama
süresi boyunca hiç trace almadığında siler. Uygulama grup kimliğinin bir parçası
olduğundan servis eşlemesini değiştirmek yeni gruplar başlatır.

Bir grubu çözüldü olarak işaretlerken düzeltmeyi içeren sürümü **Fixed in version**
alanına girin. Geko bundan sonra grubu yalnızca kanıt servisi o `service.version`
değerini bildiren trace'ler için yeniden açar; böylece dağıtım sırasında hâlâ eski
sürümü çalıştıran örneklerdeki hatalar grubu yeniden açmaz. O sürümden eşleşen bir
trace gelmediği sürece grup listesi **Resolved in 1.4.2** gösterir.

Ekibin bildiklerini kaydetmek ve Jira, Linear veya GitHub kaydına bağlantı vermek
için özetteki **Add a note or issue link** seçeneğini kullanın. Grup listesi bir
**Issue** bağlantısı gösterir; `/mcp` üzerindeki `list_failure_groups` bunları `note`
ve `issue_url` olarak döndürür. Notlar, değerlendirme durumları kadar
saklanır. Değerlendirme yapabilen herkes bunları düzenleyebilir;
denetim günlüğü değişikliği not metnini içermeden kaydeder.

Trace sayfasındaki **Pin trace**, örneğin bir hata kaydına eklenen yeniden üretim kanıtını
saklamak için, trace'i saklama süresi dolduğunda veya kapasite sınırına ulaşıldığında da korur. Trace
sayfası ve listeler trace'i sabitleyen kişiyle birlikte **Pinned** olarak işaretler;
**More filters** → **Pinned traces only** bunları listeler ve **Settings** sayılarını
gösterir. Değerlendirme yapabilen herkes sabitleyebilir ve sabitlemeyi kaldırabilir;
denetim günlüğü her iki işlemi de kaydeder.

Özette ve her başarısız trace'te bulunan **Copy as bug evidence**, bir hata kaydına
yapıştırılacak Markdown açıklamasını kopyalar: hata, işlem ve servis, istek sonucu
ve süresi, alınma zamanları ve Geko'ya dönüş bağlantıları. Bir trace'in kopyası saklanan
istisna mesajını içerir; bir grubunki hiçbir zaman içermez. Ayarlandığında bağlantılar
`public_url` kullanır.

Gruplar her trace'in birincil kanıtını kullanır. Uygulama, ad alanı, servis, ortam,
işlem, hata sınıflandırması, istisna türü ve span HTTP durumu bir grubu tanımlar.
Farklı örnek kimlikleri veya mesajlar grubu bölmez; türü olmayan istisnalar daha
geniş gruplar oluşturur. Sayılar tüm istisna olaylarını değil, saklanan trace'leri kapsar.

İlk sayfa SSE aracılığıyla otomatik güncellenir. Canlı göstergesinin yanındaki
**Pause**, mevcut sonuçları yerinde tutar. Odaklanmış bağlantılar ve seçili metin
korunur; istendiğinde **Refresh results** seçeneğini kullanın. Eski sayfalar sabit
kalır ve elle yenileme JavaScript olmadan çalışır. Başka bir işlemin doğrudan
veritabanında yaptığı değişiklikler elle yenileme gerektirir. Canlı akışı yalnızca
Geko'nun kendi sayfaları açabilir; siteler arası `Sec-Fetch-Site` başlığı gönderen
tarayıcılar reddedilir.

## Bildirimler {#notifications}

Bir hata grubu ilk kez alındığında veya çözülmüş bir grup tekrarlandığında mesaj
göndermek için `GEKO_WEBHOOK_URL` ayarlayın. Susturulmuş gruplar hiçbir zaman bildirim
göndermez. Geko her 30 saniyede bir kontrol eder ve her kontrolde en fazla beş mesaj,
ardından bir özet gönderir.

Webhook'a ulaşılamazsa veya webhook HTTP 408, 425, 429 ya da 5xx yanıtı verirse Geko
24 saate kadar yeniden dener; her başarısızlıktan sonra en fazla 15 dakikaya çıkan daha
uzun bir süre bekler. Diğer webhook'lar gecikmez ve bu arada susturulan bir grup
gönderilmez. Diğer 4xx yanıtları günlüğe yazılır ve yeniden denenmez. Yeni grupların
yeniden denemeleri bellekte tutulur; yeniden başlatma bunları siler. Haftalık özet ve
test bildirimleri yeniden denenmez.

`GEKO_WEBHOOK_FORMAT`, `slack`, `discord`, `ntfy` veya `json` değerini alır. Slack,
Discord ve ntfy.sh URL'leri otomatik tanınır; diğer URL'lere `event` (`new_group`,
`reopened_group`, `summary`, `digest` veya `test`), `text` özeti, grup alanları ve
arayüze yönlendiren bir `url` değeri içeren JSON gönderilir. Bağlantılar `public_url` kullanır;
ayarlanmamışsa arayüz adresini kullanır. Mesajlar istisna türünü, işlemi, servisi ve
sayıları içerir; gizli bilgi içerebilen istisna mesajlarını asla içermez. **Settings**,
webhook'un ana makinesini gösterir ve yapılandırılmış her webhook'a bildirim gönderen
**Send test notification** seçeneğini sunar. Bu bir alarm sistemi değildir: eşik veya
üst sorumlulara iletme yoktur ve Geko'ya hiç ulaşmayan bir trace'teki hata hiçbir şey göndermez.

Her ekibe yalnızca kendi gruplarını göndermek için `GEKO_APPLICATION_WEBHOOKS`
değerini virgülle ayrılmış `application=url` çiftleri olarak ayarlayın; örneğin
`Storefront=https://hooks.slack.com/services/…,Reporting=https://ntfy.sh/reporting`.
Bir grup `GEKO_WEBHOOK_URL` yerine kendi uygulamasının webhook'una gider; böylece
`GEKO_WEBHOOK_URL` yalnızca diğer uygulamaların gruplarını alır. `GEKO_WEBHOOK_URL`
ayarlanmamışsa bu uygulamaların grupları için bildirim gönderilmez. Her webhook,
her kontrolde en fazla beş mesaj alır
ve özeti o uygulamanın gruplarına bağlanır. Biçim her URL'den çıkarılır; dolayısıyla
Slack, Discord veya ntfy.sh olmayan bir webhook JSON alır. Uygulama adları `,` veya
`=` içeremez.

### Sorumlular {#owners}

`owners`, bir grubun sorumlusu olan ekibi adlandırır; böylece henüz kimse bir not
yazmadan önce bildirim kimin bakması gerektiğini söyler:

```yaml
owners:
  services:
    payments: payments-team
  applications:
    Storefront: web-team
```

Kanıt span'inin servisine ilişkin bir kural, uygulamasına ilişkin kuraldan önce gelir.
`GEKO_OWNERS=service:payments=payments-team,application:Storefront=web-team`, YAML
kurallarının yerini alır. Bildirimler bir `Owner:` satırı, JSON'da ise bir `owner`
alanı ekler; hata grupları, grup özeti ve MCP grup araçları bunu gösterir,
**Settings** ise kuralları listeler.

### Haftalık özet {#weekly-digest}

UTC cinsinden bir hafta günü ve tam saat belirten `GEKO_DIGEST=monday 09:00`
(veya YAML'da `digest: monday 09:00`), yapılandırılmış her webhook'a son yedi günün
özetini gönderir: kaç gruba trace geldiği, yeni, yeniden açılan ve çözülen gruplar ile
en büyük gruplar. Her uygulama webhook'u kendi uygulamasının gruplarını,
`GEKO_WEBHOOK_URL` ise kalanları alır. Susturulmuş gruplar dışarıda bırakılır. JSON
webhook'ları, gruplar `digest` altında olacak şekilde `"event": "digest"` alır.
Özet bir webhook gerektirir ve yalnızca Geko planlanan saatte çalışıyorsa gönderilir.

## Uygulamaya göre depolama {#storage-by-application}

**Settings → Storage → By application**, saklanan span'lerin uygulamalar arasında
nasıl dağıldığını, her birinin boyut sınırındaki payını ve `evict_fair` politikasının
önce hangi ad alanından veya servisten veri çıkaracağını gösterir. Sayım saklanan
her trace'i okur; 100.000 trace başına yaklaşık 0,65 saniye sürer. Bu nedenle sayfa sonucu
bir dakika boyunca saklar.

## Bir hata grubunu Geko örnekleri arasında taşıyın {#move-an-error-group-between-instances}

Bir hata grubunun özetindeki **Download failure bundle**, grubu, notunu, hata kaydı
bağlantısını ve en yeni on trace'ini OTLP JSON olarak tek dosyaya kaydeder. Başka bir
Geko'da **All traces** bölümünün altındaki **Import a failure bundle**, trace'leri geri
yükler, orada oluşturdukları grubu açar ve grubun notu ile hata kaydı bağlantısı
yoksa bunları kopyalar. Çözüldü veya susturuldu durumu, bunu ayarlayan ekibe ait
olduğundan geride kalır. Zaten saklanan trace'ler atlanır; bu yüzden bir paketi iki kez
içe aktarmak hiçbir şeyi değiştirmez. İçe aktarma, trace geri yüklemede olduğu gibi
yönetici (admin) rolünü gerektirir.

## Bir trace'i aktarın {#transfer-a-trace}

Bir trace'i açın ve **Download OTLP JSON** seçeneğini seçin. Başka bir Geko örneğine
yüklemek için **All traces** bölümünün altındaki **Restore a trace** seçeneğini
seçin. Her dosya tek bir trace içerir ve 4 MiB ve 2.048 span ile sınırlıdır. Sınırı aşan
bir trace bu özellik aracılığıyla indirilemez.

İndirme ve geri yükleme, Geko örneğinin geçerli maskeleme politikasını uygular. Dosya span
zamanlamasını, kimlikleri, ilişkileri ve saklanan telemetriyi taşır. Geko geri
yüklemede yeni bir alınma zamanı atar. Uygulama atamaları ve saklama ayarları hedef
veritabanına aittir. Zaten saklanan bir trace yeniden geri yüklenmez (HTTP 409);
dolayısıyla bir dosya mevcut bir trace'e hiçbir zaman span ekleyemez; bunun yerine
saklanan trace'i açın.
