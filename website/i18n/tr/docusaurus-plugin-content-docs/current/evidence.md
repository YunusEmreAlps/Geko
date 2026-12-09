# Çevrimdışı kanıt paketleri

Toplanan çalıştırma kanıtlarını çalışan bir Geko örneği olmadan paylaşın.
[Dokümantasyon dizini](README.md).

**Henüz yayımlanmamış, kaynak kodda bulunan özellik:** Yerel kaynak koddan derleyin;
bu komutlar v0.2.0'da bulunmaz. `geko run --report after -- <your test command>`
tamamlandıktan sonra:

```sh
geko evidence preview --from after --json
geko evidence pack --from after --out investigation-package
geko evidence inspect --from investigation-package --json
```

`--json` kullanılmadığında özet; kanıt toplama ve paketleme zamanlarını UTC olarak,
bütünlük ve gizlilik denetimlerinin sonuçlarını, listelenen hataları, dışa aktarılan
trace dosyalarını, kısaltma durumunu, karşılaştırma olup olmadığını ve paket içeriğinin
bayt cinsinden boyutunu gösterir.
Eksik bir sayı sıfır olarak değil, `unknown` olarak yazdırılır. Önizlemedeki paket
zaman damgası önerilen değerdir; önizleme dosyaya hiçbir şey yazmaz. Önizleme ve paketleme,
tamamlanmış paketin bütünlüğünü doğrulamaz. Bu denetim için inspect çalıştırın. `Comparison: included`, yakalanan dosyanın mevcut olduğu anlamına gelir;
gözlemlerinin bir düzeltmeyi kanıtladığı anlamına gelmez. JSON alanları ve paket
içerikleri değişmez.

Çıktı dizini henüz oluşturulmamış olmalı, üst dizini ise mevcut olmalıdır. Önizleme, önerilen
dosyaları yazmadan doğrular ve listeler. Paketleme kaynağı değiştirmez, dosyaları
0600 moduyla (platform izinlerine bağlı olarak) oluşturur ve `manifest.json`
dosyasını en son yayımlar. Kesintiye uğrayan bir yazma işlemi eksik bir dizin
bırakabilir; yeniden denemede yeni bir çıktı yolu seçin. Raporu oluşturan süreç
dosyaları güncellerken paketleme yapmayın: dosyalar sırayla okunur; tek bir atomik
veritabanı anlık görüntüsünden alınmaz.

Paketler standart biçime getirilmiş `run.json`, `report.json`, oluşturulan bir `README.md`,
her biri tek bir trace içeren en fazla 25 OTLP JSON dosyası ve varsa iki anlık
görüntüsünden yeniden hesaplanan bir karşılaştırma içerir. Diğer Markdown dosyaları, yapılandırma ve kimlik bilgileri dahil, bunların
dışındaki kaynak dosyaları yok sayılır. Trace dosyaları kendi kimlikleriyle
eşleşmelidir; bilinen rapor sayıları dosyalarla eşleşmelidir. Bazı trace dosyaları
toplanmış olsa bile elde edilemeyen sayılar bilinmiyor olarak kalır. Testlerdeki koşul denetimlerinin
sonuçları dahil edilmez.

Trace maskeleme varsayılan olarak `strict` değerindedir; istisna mesajlarını ve yığın
izlerini kaldırır, mevcut tür/özet gösterimini kullanır. `--redaction best_effort`,
önizleme ve paketlemede bilinen kalıplara göre maskeleme kullanmak için açıkça
seçilmelidir. Her iki mod da varsayılan alan saklama ilkesini yeniden uygular; bu nedenle özel olarak saklanan alanlar
pakete dahil edilmeyebilir. Anlık görüntü etiketleri ve diğer meta veriler toplandıkları haliyle
kalır ve hâlâ hassas veri içerebilir. Paylaşmadan önce dosyaları inceleyin; iki mod
da paketin gizli bilgi içermeyeceğini garanti etmez.

`geko.evidence/v1` bildirim dosyası; kanıtların toplandığı bağlamı, verilerin kısmi
olup olmadığını, maskeleme ilkesini ve her dosyanın boyutunu/SHA-256 değerini kaydeder. Inspect komutu; Geko
yapılandırmasını yüklemeden, bir sunucuyla iletişime geçmeden, verileri geri
yüklemeden veya içeriği çalıştırmadan yakalanan baytları, yolları, kimlikleri ve
meta verileri denetler. `integrity_verified: true` bu denetimi doğrular;
`privacy_verified` false olarak kalır. Özet değerleri, dosyaları hazırlayan kişinin kimliğini doğrulamaz.
Kapsam yalnızca saklanan verilerle sınırlıdır. Hangi verilerin çalıştırmaya ait
olduğu kaynak raporda bildirilir; hataların görülmemesi bir düzeltmeyi kanıtlamaz. Gerekiyorsa tekil
`traces/*.json` dosyalarını **Traces > All traces > Restore a trace** üzerinden geri
yükleyin; trace'lerin özgün çalıştırmayla ilişkisi otomatik olarak geri yüklenmez.

Girdi sınırları şunlardır: trace başına 4 MiB ve 2.048 span, çalıştırma anlık görüntüsü için
2 MiB, rapor meta verileri için 64 KiB, karşılaştırma için 5 MiB, bildirim dosyası için
128 KiB ve toplam paket içeriği için 64 MiB. Paketleme, bu sınırlar içindeki çıktıyı
bellekte tutar. Inspect komutu da sağlama toplamı doğrulanmış girdiyi, anlamsal
doğrulama için bellekte tutar. Bu sınırlar dosyalar içindir; sürecin bellek
kullanımına ilişkin bir garanti vermez. Sembolik bağlantılar, normal dosya olmayan öğeler, beklenmeyen paket
dosyaları ve güvenli olmayan yollar reddedilir.

Tekrarlanabilir bir başarısız çalıştırma, kaynak kod düzeltmesi ve karşılaştırma
örneği için [paketlenmiş sentetik örneği adım adım](agent-walkthrough.md#include-a-portable-evidence-package)
deneyin.

## Paketleri karşılaştırma {#compare-packages}

Canlı veriler silindikten sonra taşınabilir kanıtları karşılaştırmak için tekil
dosyalar yerine paket dizinlerini verin:

```sh
geko compare-runs --baseline before-package --candidate after-package --json
```

Her dizin eksiksiz bir `geko.evidence/v1` paketi olmalıdır. Pakete alınan `run.json`
kullanılmadan önce bildirilen her dosyanın bütünlüğü, boyutu, yolu ve anlamsal
tutarlılığı denetlenir. Anlık görüntünün kendisi bozulmamış olsa bile değiştirilmiş
bir trace veya README işlemin başarısız olmasına yol açar; sıradan rapor dizinleri paket
değildir. Anlık görüntü, dosya yeniden açılmadan doğrulanmış olan aynı baytlardan okunur.
Paketler sırayla doğrulanır. Taraflardan biri bunun yerine mevcut bir çalıştırma
kimliği veya bağımsız bir anlık görüntü dosyası olabilir; bağımsız dosyalar paket
düzeyinde bütünlük denetimi sağlamaz. Adı kendi başına geçerli bir çalıştırma kimliği
olan bir dizinde kimlik yerine yolu seçmek için başına `./` ekleyin.

İki paketi karşılaştırmak için yapılandırma, veritabanı, sunucu veya geri yükleme
gerekmez. Sonuçlar mevcut karşılaştırma JSON yapısını korur; `partial`/`unavailable` durumları
kanıtların toplandığı andaki kapsamı yansıtır. Bir paketin kayıtlı karşılaştırması doğrulanır, ancak bu iki anlık
görüntünün istenen karşılaştırmasının yerine kullanılmaz. Bu işlem dosyaları hazırlayan kişinin kimliğini veya gizliliği
doğrulamaz, aynı testlerin seçildiğini kanıtlamaz ve trace'lerin çalıştırmayla
ilişkisini geri yüklemez. Trace referansları mevcut arayüzde kullanılamayabilir.

## GitHub Action ile paylaşma {#github-action-handoff}

Action'ın kaynak kod sürümünde `package-evidence: "true"` ile aynı katı
maskeleme ve preview/pack/inspect akışını kullanabilirsiniz. Yalnızca doğrulanmış
paket yüklenebilir; paket alınamazsa ham raporlara dönülmez ve test komutunun
çıkış kodu değişmez. Varsayılan davranış, mevcut ham rapor artifact'ini yüklemektir.
Hem Action hem de Geko sürümü bu özelliği desteklemelidir; v0.2.0'da bulunmaz.
[Action yapılandırmasını ve çıktıların anlamını](agents.md#optional-verified-package-source-builds) inceleyin.
Paket bütünlüğü gizliliği doğrulamaz; bu seçenek mevcut iş özetini, PR yorumunu
veya komut günlüklerini maskelemez.

## Dahil edilmeyenler {#what-is-not-included}

Paketler testlerdeki koşul denetimlerinin sonuçlarını, komut günlüklerini, kaynak kodu veya MCP
konuşma dökümlerini içermez. Hangi verilerin çalıştırmaya ait olduğu raporda bildirilir.
Mevcut arayüz tekil trace dosyalarını geri yükleyebilir; tüm paketi otomatik olarak
içe aktarma özelliği henüz yoktur. Kaydedilmiş bir karşılaştırma, saklama süresi dolduğu için canlı veriye ait
bağlantılar kullanılamaz hale geldikten sonra da yararlı olabilir; eksik kanıtlar ve
`not_observed` bir düzeltmenin kanıtı değildir.
