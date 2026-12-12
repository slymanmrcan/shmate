# shmate

[English](README.md) · [Katkı rehberi](CONTRIBUTING.md) · [Güvenlik](SECURITY.md) · [MIT lisansı](LICENSE)

shmate, sunucuda çalışırken dosyaları, sistem bilgilerini, dinleyen portları ve disk kullanımını terminalinin yanında gösterir. Dizin değiştirdiğinde dosya listesi seni takip eder. Panelleri açıp kapattığında aynı kabuk oturumu, komut geçmişi ve yazmakta olduğun satır korunur.

**Erken önizleme.** Linux ve macOS üzerinde çalışır. Uzak sunucunun verilerini görmek için önce SSH ile bağlan, ardından **shmate’i sunucuda başlat**. Bilgisayarında açtığın shmate içinden SSH bağlantısı kurarsan paneller yerel bilgisayarını göstermeye devam eder. Gerçek bir Linux sunucusunda uçtan uca SSH doğrulaması henüz tamamlanmadı.

## Kaynak koddan kurulum

Linux veya macOS üzerinde Go 1.27.5 ya da daha yeni bir sürüm kullan. Kurulumu kendi kullanıcı hesabınla yap.

```sh
git clone https://github.com/slymanmrcan/shmate.git
cd shmate
sh ./install.sh
"$HOME/.local/bin/shmate"
```

Betik bu dizindeki kaynak kodu derler ve `~/.local/bin` altındaki yalnızca `shmate` dosyasını değiştirir. Kabuk ayarlarına dokunmaz. Bu dizin PATH içindeyse herhangi bir terminalden `shmate` yazabilirsin. Başka bir dizin seçmek için `SHMATE_INSTALL_DIR` değişkenine mutlak bir yol ver. Güncellemek için kurulum komutunu tekrarla. Kaldırmak için kurulan `shmate` dosyasını sil. Make varsa `make install` ile aynı kurulumu yapabilir veya `make run` ile kurmadan deneyebilirsin.

## İlk oturum

1. **Ctrl+G** tuşlarına basıp bırak, ardından **1** tuşuna bas. Files paneli açılır. Terminale yazmaya devam edebilirsin.
2. `cd internal/app` komutunu çalıştır. Dosya listesi yeni dizini gösterir. Terminalin en az 120 sütunsa **Ctrl+G** ardından **s** ile ikinci paneli aç.
3. **Ctrl+G** ardından **Tab** ile panele geç. **Esc** ile terminale dön.
4. Çıkmak için `exit` yaz veya boş komut satırında **Ctrl+D** tuşlarına bas.

shmate, `$SHELL` ile belirlenen kabuğu etkileşimli giriş modunda açar. Değişken boşsa `/bin/sh` kullanır. Kabuğun başlangıç dosyaları çalışır. **Yalnızca paneller salt okunurdur.** Terminale yazdığın ya da yapıştırdığın komutlar kendi hesabının yetkileriyle çalışır. İlk denemeyi normal kullanıcıyla ayrı bir oturumda yap. shmate ağ portu açmaz, arka plan servisi veya SSH anahtarı yapılandırması gerektirmez.

## Linux sunucuya kurulum

Betik x86-64 ve ARM64 mimarilerini otomatik tanır. Sunucuda `sh`, gzip destekli `tar`, `awk`, `sha256sum` ve standart Linux araçları yeterlidir. Go veya Make gerekmez. Betik seçilen arşivi `SHA256SUMS` ile doğruladıktan sonra kurulu dosyayı değiştirir. Betiği ve paketleri güvendiğin bir kaynaktan al. Aynı kaynaktan alınan özet dosya bütünlüğünü kontrol eder, yayıncının kimliğini doğrulamaz.

### Kendi paketini gönder

Bu yöntem ilk GitHub sürümü yayımlanmadan da çalışır. Geliştirme bilgisayarında iki mimari için paket oluştur. Örnekteki `user@server` değerini kendi SSH adresinle değiştir.

```sh
make package-linux
ssh user@server 'mkdir -p shmate-setup'
scp bin/install.sh bin/SHA256SUMS bin/shmate-linux-*.tar.gz user@server:shmate-setup/
ssh user@server
```

SSH oturumunda aşağıdaki komutları çalıştır.

```sh
cd ~/shmate-setup
sh ./install.sh --from-dir .
"$HOME/.local/bin/shmate"
```

### Yayımlanmış sürümü kur

[GitHub Releases](https://github.com/slymanmrcan/shmate/releases) sayfasında `install.sh`, `SHA256SUMS` ve iki Linux arşivini içeren bir sürüm yayımlandığında o sürümün kurulum betiğini indirip incele. En son kararlı sürüm için `sh ./install.sh --release` kullan. Ön sürümler dahil belirli bir sürüm için `sh ./install.sh --release ETİKET` komutunda `ETİKET` yerine `v` ile başlayan sürüm etiketini yaz. Bu yöntemler HTTPS üzerinden `curl` kullanır. Henüz sürüm yoksa kaynak koddan kurabilir veya kendi paketini gönderebilirsin.

## Paneller

| Ctrl+G sonrası | Panel | Gösterilen bilgiler |
| --- | --- | --- |
| `1` | Files | Çalışma dizinindeki en fazla 256 girdinin adı ve üst verileri. Klasörler önce gelir ve `/` ile biter. `256+` işareti listenin eksik olduğunu gösterir. Ayrıntı düzeyini değiştirerek izinleri ve sayısal kullanıcı kimliklerini görebilirsin. |
| `2` | System | Makine adı, işletim sistemi, mimari, mantıksal işlemci sayısı, renk profili, kabuk, terminal boyutu ve işlem kimliği. Linux’ta ayrıca tahmini kullanılan/toplam RAM, 1/5/15 dakikalık yük ortalamaları ve çalışma süresi. |
| `3` | Ports | Linux’ta IPv4 ve IPv6 üzerinde dinleyen yerel TCP soketleri ve bir uzak uca bağlı olmayan UDP soketleri. Bir adresin listelenmesi o porta internetten erişilebildiğini göstermez. |
| `4` | Disk | Çalışma dizininin bulunduğu dosya sisteminde kullanılan, kullanılabilir ve toplam alan. Alt dizinler taranmaz. |
| `5` | Commands | Sabit Linux komut rehberi. Bir satır seçmek komutu terminale göndermez veya çalıştırmaz. Komutu yazmadan önce risk işaretlerini incele. |

**Yenileme.** Veriler panel açıldığında okunur. Görünen panelleri **Ctrl+G** ardından **r** ile yenile. Panel odaktaysa doğrudan **r** yeterli. Files ve Disk, terminalde Enter’a bastıktan kısa süre sonra da güncellenir. Uzun süren bir komuttan sonra elle yenile. Gizli paneller düzenli sorgu yapmaz.

**Sınırlar.** Çalışma dizini Linux’ta `/proc/<pid>/cwd`, macOS’ta `/usr/sbin/lsof` ile bulunur. Linux’ta `/proc` verileri konteynerin içinde ana makinenin kaynaklarını yansıtabilir. Okunamayan ölçümler `-` ile gösterilir. Ports, geçerli ağ ad alanında her soket tablosundan en fazla 1 MiB okur ve toplamda en fazla 256 satır gösterir. `Partial list` sınır aşıldığını, tablo eksikliğini veya okunamayan satırları belirtir. `Socket data unavailable` hiçbir tablonun okunamadığı anlamına gelir. Portların hangi sürece ait olduğu ve sürekli izleme bu sürümde yoktur.

## Kısayollar

macOS’ta da Control tuşunu kullan. Her kısayolda önce Ctrl+G tuşlarına basıp bırak.

| Sonraki tuş | İşlem |
| --- | --- |
| Ok tuşları ve Enter | Alt menüden panel seç. Esc ile iptal et. |
| `1`–`5` | Klavye odağını değiştirmeden sekme aç. |
| `v`, `h`, `s` | Sağ panel, alt panel veya en az 120 sütunda üst üste iki panel. |
| Tab | Terminalle panel arasında geçiş yap. |
| `z` | Panelleri gizle veya geri getir. |
| `x`, `+`, `d` | Sekmeyi kapat, yeni sekme seç veya ayrıntı düzeyini değiştir. |
| `r` | Görünen verileri yenile. |
| `[` | Önceki terminal çıktısında oklar, j/k veya Page Up/Down ile gezin. Esc ile dön. |
| Ctrl+G | Kabuğa doğrudan Ctrl+G gönder. |
| `q` ardından `y` | shmate’i ve içindeki kabuğu kapat. Enter veya Esc ile iptal et. |

Panel odaktayken `1`–`5` veya `+` ile sekme ekleyebilir, `[` ve `]` ile sekmeler arasında geçebilir, `x` ile sekmeyi kapatabilirsin. Tab tek panelde sekmeyi, çift panelde odağı değiştirir. Listelerde j/k, oklar veya g/G kullan. 80×24 hücrenin altında paneller gizlenir ve klavye terminale döner. Pencere büyüdüğünde sekmeler geri gelir.

## Sorun giderme

- Doğrudan SSH komutuyla başlatıyorsan `ssh -t user@server '~/.local/bin/shmate'` ile etkileşimli terminal ayır.
- shmate’in zaten çalıştığı uyarısını alırsan önce `exit` ile çık veya yeni bir terminal sekmesi aç. İç kabukta `SHMATE_ACTIVE=1` ayarlanır.
- Renkler için System panelindeki COLORS satırına bak. Başlatmadan önce `TERM`, `NO_COLOR` ve `tput colors` değerlerini kontrol et. Tek renkli arayüz için `NO_COLOR=1`, ASCII çizgiler için `LC_ALL=C` kullanabilirsin. İç kabuk bu değişkenleri devralır ve `TERM=xterm-256color` kullanır.
- Bir panel veri okuyamıyorsa platformu ve erişim kısıtlarını kontrol et. Paneli doldurmak için yetkileri genişletme.

[Katkı rehberi](CONTRIBUTING.md) test ve derleme adımlarını, [yol haritası](docs/ROADMAP.md) tamamlanan ve planlanan özellikleri açıklar.

shmate [MIT lisansı](LICENSE) ile dağıtılır. Kopyalarda veya yazılımın önemli bölümlerinde telif ve izin bildirimini koru. Linux arşivlerine üçüncü taraf lisansları ve bildirimleri de eklenir.
