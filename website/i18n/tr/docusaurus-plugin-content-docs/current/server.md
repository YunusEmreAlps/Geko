# Geko'yu ekip için çalıştırma

Birden fazla uygulama veya ekip üyesi için tek bir Geko örneği çalıştırın.
Docker'da token kullanın veya bir sunucuda TLS arkasında çalıştırın. [Dokümantasyon dizini](README.md).

## Docker'da token kullanma {#docker-with-a-token}

Docker köprü ağını kullanmak ve bir port yayımlamak için bir erişim token'ı ve
konteyner içinden erişilebilen bir adres yapılandırın. Loopback dışındaki bir adres
ayrıca `GEKO_ALLOW_PLAINTEXT=true` gerektirir; bu, adrese yalnızca güvenilir bir ağın
veya TLS proxy'sinin erişebildiğini onaylar. Bu örnek portu Docker ana makinesinin
loopback arayüzünde yayımlar. [Docker port yayımlama](https://docs.docker.com/engine/network/port-publishing/)

```sh
export GEKO_ACCESS_TOKEN="$(openssl rand -hex 32)"
docker run --rm -p 127.0.0.1:4318:4318 -v geko-data:/data \
  -e GEKO_ACCESS_TOKEN -e GEKO_LISTEN_ADDR=0.0.0.0:4318 -e GEKO_ALLOW_PLAINTEXT=true ghcr.io/yunusemrealps/geko
```

[http://127.0.0.1:4318](http://127.0.0.1:4318) adresini açın ve token ile oturum
açın. Tarayıcı oturumu 7 gün boyunca veya Geko yeniden başlatılana kadar açık kalır;
kenar çubuğundaki **Sign out** oturumu sonlandırır. Betikler token'ı Bearer token
olarak veya `geko` kullanıcısı için Basic parolası olarak gönderebilir. OTLP/HTTP ve
OTLP/gRPC istemcileri için
`OTEL_EXPORTER_OTLP_TRACES_HEADERS="authorization=Bearer%20${GEKO_ACCESS_TOKEN}"`
ayarlayın. API ve sağlık denetimi istemcileri ayrıca
`Authorization: Bearer <token>` gönderebilir. Docker üzerinden gRPC almak için ayrıca
`GEKO_GRPC_ADDR=0.0.0.0:4317` ayarlayın ve `127.0.0.1:4317:4317` yayımlayın.

Başka bir makineden erişim için aşağıdaki [Sunucuda çalıştırma](#run-on-a-server)
bölümüne bakın.

## Sunucuda çalıştırma {#run-on-a-server}

Tek bir Geko örneği, örneğin yan projeleriniz veya geliştirme ve hazırlık (staging)
ortamlarınız gibi birden fazla uygulamanızdan trace alabilir. Bu bir üretim izleme
sistemi değildir: yalnızca trace'leri saklar ve bunları tek bir SQLite dosyasında tutar.
Geko'nun [bildirimleri](investigate.md#notifications) yeni hata gruplarını haber verir;
eşik aşımı veya hizmetin kesintisiz çalışması hakkında bilgi vermez. Üretim ortamındaki
trace'lerde genellikle örnekleme yapılır;
dolayısıyla elenen bir trace'teki hata Geko'ya hiçbir zaman ulaşmaz.

[`deploy/`](https://github.com/YunusEmreAlps/geko/tree/master/deploy), TLS sertifikası
alan ve OTLP/HTTP, OTLP/gRPC ile arayüzü 443 portunda sunan Caddy ile bir Docker
Compose kurulumu içerir:

```sh
cd deploy
cp .env.example .env   # set GEKO_DOMAIN, GEKO_ACCESS_TOKEN and GEKO_INGEST_TOKENS
docker compose pull geko && docker compose up -d
```

Bu, yayımlanmış `ghcr.io/yunusemrealps/geko` imajını çalıştırır. `0.2.0` gibi bir
sürümü sabitlemek için `.env` içinde `GEKO_VERSION` ayarlayın veya bunun yerine
yerel kaynak kodu derlemek için `docker compose up -d --build` çalıştırın.

- **Erişim token'ı** (`GEKO_ACCESS_TOKEN`): arayüzde tam erişimle oturum açar.
  Uygulama yapılandırmasına koymayın.
- **Veri alım token'ları** (`GEKO_INGEST_TOKENS`): uygulama başına bir adet,
  `name=token` çiftleri olarak tanımlanır. Yalnızca trace dışa aktarabilirler; bu nedenle
  sızan bir token saklanan verileri okuyamaz ve diğerlerini değiştirmeden tek bir
  uygulamanın token'ını iptal edebilirsiniz. **Settings** değerleri değil, yalnızca
  adları listeler.
- **Bağlı veri alım token'ları** (`GEKO_INGEST_APPLICATIONS`): bir veri alım
  token'ını `name=application` çiftleri olarak tek bir uygulamaya bağlar; örneğin
  `storefront=Storefront`. Bu token ile dışa aktarılan ve `service.namespace`
  içermeyen span'ler o uygulama altında saklanır; böylece uygulamanın ad alanı
  ayarlaması gerekmez. Başka bir uygulamayı belirten dışa aktarım bütünüyle HTTP
  403 veya gRPC `PermissionDenied` ile reddedilir; böylece bir token başka bir
  ekibin uygulamasına yazamaz. **Settings** her bağlantıyı gösterir ve alıcı tanıları
  reddedilen dışa aktarımları sayar.
- **Okuma token'ları** (`GEKO_READ_TOKENS`): kodlama ajanları, betikler ve yalnızca
  inceleme yapan ekip arkadaşları içindir. Ekip arkadaşları bunlardan biriyle arayüzde
  oturum açar. Arayüzü, sorgu API'sini ve `/mcp` yolunu açabilirler; eşlemeleri
  değiştiremez, grupları değerlendiremez veya trace'leri geri yükleyemezler.
- **Değerlendirme token'ları** (`GEKO_TRIAGE_TOKENS`): QA mühendisleri ve nöbetçi
  kişiler için okuma erişimine ek olarak hata gruplarını çözme, sessize alma ve yeniden
  açma olanağı verir. Her kişiye kendi token'ını verin: token adı, grubu çözen veya
  sessize alan kişi olarak gösterilir ve [denetim günlüğüne](#audit-log) kaydedilir.
- **Maskeleme**, erişim token'ı olduğunda varsayılan olarak `strict` değerindedir;
  bu nedenle sunucuda istisna bilgisi olarak türler ve mesaj özetleri saklanır;
  mesajlar ve yığın izleri saklanmaz. Bunları da saklamak için `GEKO_REDACTION=best_effort`
  ayarlayın. Bu modda e-posta adresleri, kart numaraları, IBAN'lar ve TCKN'ler
  bilinen kalıplara göre maskelenir. Bkz. [Gizlilik](configuration.md#privacy).
- Kenar çubuğundaki **Connect**, bir servis için ortam değişkenlerini Bash,
  PowerShell veya Docker Compose biçiminde üretir. Her uygulamayı kendi veri alım
  token'ıyla Geko'nun alan adına yönlendirin:

  ```sh
  OTEL_EXPORTER_OTLP_ENDPOINT=https://geko.example.com
  OTEL_EXPORTER_OTLP_HEADERS="authorization=Bearer%20<ingest token>"
  OTEL_RESOURCE_ATTRIBUTES=service.namespace=Storefront
  ```

  Aynı uç nokta `http/protobuf` ve `grpc` için çalışır.
- `GEKO_PUBLIC_URL`, arayüzün konteyner adresi yerine genel trace uç noktasını
  göstermesini sağlar.
- `GET /healthz` ve `GET /readyz` token gerektirmez. Veritabanı yanıt vermediğinde
  `/readyz` 503 döndürür. `GET /metrics`, alıcı sayaçlarını ve depolama boyutlarını
  Prometheus biçiminde bir okuma token'ına sunar.
- [Collector Doctor](collector-doctor.md), Collector YAML dosyasını ve metrikleri
  Geko sunucusunun ortamından okur. Docker'da YAML dosyasını salt okunur bağlayın
  ve `metrics_url` değerini Geko konteynerinden erişilebilen bir uç noktaya
  yönlendirin. Loopback URL'si Geko konteynerinin kendisini ifade eder.
- [Telemetri Bütçesi](telemetry-budget.md), çalışan Geko örneği için kabul edilen
  span hacmini raporlar. Raporunu okumak için bir okuma token'ıyla
  `geko budget --server https://geko.example.com --json` kullanın.
- Reddedilen kimlik bilgileri istemci adresiyle günlüğe kaydedilir: ilk olay hemen,
  ardından her dakika adres başına bir sayı. Geko adresleri engellemez; çünkü proxy
  arkasında tüm istemciler proxy adresini paylaşır. 32 veya daha fazla rastgele
  karakterden oluşan token'lar çevrimiçi denemelerle tahmin edilemez.
- Geko çalışırken yedek alın: `docker compose exec geko /geko backup /data/backup.db`,
  ardından `docker compose cp` ile dosyayı dışarı kopyalayın.
- Bir hata grubu ilk kez göründüğünde veya çözülmüş bir grup tekrarlandığında mesaj
  almak için `GEKO_WEBHOOK_URL`, her uygulamanın gruplarını kendi ekibine göndermek
  için `GEKO_APPLICATION_WEBHOOKS` ayarlayın. Bkz. [Bildirimler](investigate.md#notifications).
- Kodlama ajanları sunucuya `/mcp` veya `geko failures --server` üzerinden erişir.
  Bkz. [Kodlama araçlarından trace'leri okuyun](agents.md).

Docker olmadan [`deploy/geko.service`](https://github.com/YunusEmreAlps/geko/blob/master/deploy/geko.service),
Geko'yu kendi ters proxy'nizin arkasında, loopback üzerinde systemd altında
çalıştırır. Herhangi bir proxy için Host ve Authorization başlıklarını koruyun, en
az 5 MB istek gövdelerine izin verin (nginx varsayılanı 1 MB'dir), gRPC'yi HTTP/2
üzerinden proxy'leyin ve `text/event-stream` yanıtlarını tamponlamayın.

Ortam değişkenlerinde ayarlanan token'lar yeniden başlatmada etkili olur. Yeniden
başlatmadan token eklemek veya yenilemek için bunları bir dosyada tutun ve üç token
değişkeni yerine `GEKO_TOKENS_FILE` değerini bu dosyanın yoluna ayarlayın:

```yaml
access: <token>
ingest:
  storefront: <token>
  reporting: <token>
read:
  claude: <token>
```

Değerlendirme token'ları için aynı `name: <token>` biçiminde `triage:` ekleyin;
veri alım token'larını bağlamak için `name: application` biçiminde
`ingest_applications:` ekleyin. `GEKO_INGEST_APPLICATIONS` dosyayla birlikte
kullanılamaz. Geko dosyayı her 5 saniyede bir kontrol eder. Geçerli bir değişiklik
tüm dinleyicilere aynı anda uygulanır ve tüm tarayıcı oturumlarını kapatır; böylece
token yenilendiğinde eski token ile başlatılan oturumlar da sonlanır. Geçersiz
bir dosya günlüğe kaydedilir ve mevcut token'lar kullanılmaya devam eder. Dosyayı
yalnızca Geko kullanıcısının okuyabilmesini sağlayın.

## Roller {#roles}

Oturum açmış her kullanıcı veya istemci üç rolden birine sahiptir. Her rol,
tabloda kendinden önceki rollerin yetkilerini de içerir.

| Rol | Kim | Yapabildikleri |
| --- | --- | --- |
| `viewer` | Okuma token'ları | Arayüzü, sorgu API'sini, `/metrics` yolunu ve `/mcp` üzerindeki salt okunur araçları açabilir. |
| `triager` | Değerlendirme token'ları | Ayrıca arayüzde hata gruplarını çözebilir, sessize alabilir, yeniden açabilir ve notlarını düzenleyebilir; `GEKO_MCP_TRIAGE=true` ile `/mcp` üzerindeki `set_group_state` aracılığıyla da bu işlemleri yapabilir. |
| `admin` | Erişim token'ı | Ayrıca servisleri uygulamalara eşleyebilir, trace'leri geri yükleyebilir ve test bildirimleri gönderebilir. |

Kenar çubuğu kimin oturum açtığını ve rolünü gösterir. Sayfalar rolün kullanamayacağı
eylemleri gizler ve sunucu bunları reddeder.

## Proxy üzerinden oturum açma {#sign-in-through-a-proxy}

Token dağıtmak yerine [oauth2-proxy](https://oauth2-proxy.github.io/oauth2-proxy/)
gibi kimlik doğrulayan bir ters proxy'nin kimlik sağlayıcınızla oturum açmasını
sağlayabilirsiniz. Proxy, kullanıcının adını veya e-posta adresini içeren bir başlık
ayarlar ve Geko buna yalnızca proxy'nin adreslerinden geldiğinde güvenir:

```sh
GEKO_PROXY_USER_HEADER=X-Auth-Request-Email
GEKO_PROXY_TRUSTED_IPS=172.16.0.0/12          # the proxy's address or network
GEKO_PROXY_ROLES=alice@example.com=admin,qa@example.com=triager
GEKO_PROXY_DEFAULT_ROLE=viewer                 # or none to refuse unlisted users
```

- Proxy, oturum açmayı atlayan yollar dahil her yolda, istemcinin gönderdiği bu
  başlığın her kopyasını kaldırmalıdır. Aksi halde Geko proxy'nin adresine
  güvendiğinden proxy'ye erişen herkes başka bir kullanıcı adına erişebilir.
- Geko'nun dinleyicilerine yalnızca proxy erişebilmelidir. Compose kurulumunda
  Geko port yayımlamaz; dolayısıyla ona yalnızca kendi ağındaki konteynerler erişir.
- Güvenilir bir adresten başlık olmadan gelen istek, eskisi gibi token kullanır;
  böylece dışa aktarıcılar ve ajanlar veri alım ve okuma token'larını kullanmaya
  devam eder. `/v1/traces`, gRPC yolu ve `/mcp` yollarını proxy'nin oturum açma
  işleminden hariç tutun veya ajanlara ayrı bir yol verin. `/v1/traces` başlığı
  hiçbir zaman kabul etmez.
- Erişim token'ı hâlâ gereklidir ve çalışmaya devam eder.
- Roller başlangıçta okunur; değiştirdikten sonra Geko'yu yeniden başlatın.

Caddy ve oauth2-proxy ile site bloğu şöyle görünebilir:

```caddyfile
{$GEKO_DOMAIN} {
	# Runs before forward_auth: drop a client's copy of the user header on
	# every route, then forward_auth sets the signed-in user's.
	request_header -X-Auth-Request-Email

	@grpc path /opentelemetry.proto.collector.trace.v1.TraceService/*
	reverse_proxy @grpc h2c://geko:4317

	@token path /v1/traces /mcp /api/* /healthz /readyz
	reverse_proxy @token geko:4318

	handle /oauth2/* {
		reverse_proxy oauth2-proxy:4180
	}
	handle {
		forward_auth oauth2-proxy:4180 {
			uri /oauth2/auth
			copy_headers X-Auth-Request-Email
		}
		reverse_proxy geko:4318
	}
}
```

## Denetim günlüğü {#audit-log}

Her oturum açmayı, oturum kapatmayı ve değişikliği bir JSON satırı olarak kaydetmek
için `GEKO_AUDIT_LOG` değerini bir dosyaya veya standart hata için `-` değerine
ayarlayın. Compose kurulumu ve systemd birimi, veritabanının yanına `audit.jsonl` yazar.

```json
{"time":"2026-11-14T09:00:00Z","action":"group.state","actor":"qa","role":"triager","via":"session","remote":"172.18.0.3 (forwarded for 198.51.100.7)","target":"<group id>","detail":{"state":"resolved","version":"2.1"},"result":"ok"}
```

| Eylem | Kaydedildiği durum |
| --- | --- |
| `sign_in` | Birisi arayüzde oturum açar. Reddedilen bir token için actor `unknown`, result ise `denied` olur. |
| `sign_out` | Bir tarayıcı oturumu sona erer. |
| `group.state` | Bir hata grubu çözülür, sessize alınır veya yeniden açılır. `/mcp` üzerinden yapılan değişikliklerde `detail.client`, `mcp` olur. |
| `group.note` | Bir grubun notu veya hata kaydı bağlantısı kaydedilir veya kaldırılır. `detail` hata kaydı bağlantısını içerir, ancak not metnini hiçbir zaman içermez. |
| `applications.mapping`, `applications.mapping-remove`, `applications.assign`, `applications.assign-clear`, `applications.assign-discard` | Bir servis eşlemesi veya geçmiş ataması değişir. |
| `trace.restore` | Bir trace OTLP JSON'dan geri yüklenir. |
| `notifications.test` | Bir test bildirimi gönderilir. |

`actor` bir token adı, proxy kullanıcısı, erişim token'ı için `access` veya Geko
token olmadan çalışırken `local` değeridir. Günlük hiçbir zaman token değerlerini,
oturum kimliklerini veya telemetri metnini içermez. `remote`, bağlantıdan ve istemcinin
ayarlayabildiği `X-Forwarded-For` başlığından gelir; dolayısıyla bunu bir ipucu
olarak değerlendirin. Geko dosyanın sonuna yazar ve günlük dosyasını otomatik döndürmez; `copytruncate`
ile logrotate kullanın veya standart hatayı günlük toplayıcınıza gönderin.

## Salt okunur örnekler {#read-only-instances}

`read_only: true` (`GEKO_READ_ONLY=true` veya `geko serve --read-only`), bir örneğin
sakladığı verileri sunmasını sürdürürken tüm değişiklikleri reddetmesini sağlar:
dışa aktarımlar, grup değerlendirmeleri, sabitlemeler, notlar, içe aktarımlar, uygulama
eşlemeleri ve bildirim testleri HTTP 403 ile yanıtlanır. Token'lar, roller ve oturum
açma proxy'si kimin okuyabileceğine karar vermeye devam eder. Bunu arşivlenmiş bir
örnek veya olay sonrası inceleme için `geko backup` yedeğinden geri yüklenen bir
kopya için kullanın. OTLP/gRPC sunamaz.

## Herkese açık demo {#public-demo}

[`deploy/demo/compose.yaml`](https://github.com/YunusEmreAlps/geko/blob/master/deploy/demo/compose.yaml),
alan adına erişen herkes için `geko demo` komutunu Caddy arkasında salt okunur ve
token olmadan çalıştırır:

```sh
cd deploy/demo
GEKO_DOMAIN=demo.example.com docker compose up -d
```

Token olmadan yalnızca sentetik demo veri kümesi sunulur. Her istemci adresi,
anlık olarak 40'a kadar çıkabilecek şekilde saniyede 10 istek yapabilir;
`--trusted-proxy` ile, istemci adresini belirlemek için hangi proxy'nin
`X-Forwarded-For` başlığına güvenileceğini belirtin. Ziyaretçilerin gönderdiği hiçbir şey saklanmaz ve veri kümesi her
başlatmada yeniden oluşturulur.
