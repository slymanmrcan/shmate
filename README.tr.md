<h1 align="center">shmate</h1>

<p align="center">
  <strong>Yazdığın komutu silmeden dosyalara, portlara ve RAM kullanımına bak.</strong><br>
  Sunucuya tek dosya kopyala, SSH oturumunda çalıştır. Salt okunur izleme için <code>--production</code> kullan.
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#hızlı-başlangıç">Hızlı başlangıç</a> ·
  <a href="#güncelleme">Güncelleme</a> ·
  <a href="#kısayollar">Kısayollar</a> ·
  <a href="https://slymanmrcan.github.io/shmate/">Etkileşimli demo</a> ·
  <a href="https://github.com/slymanmrcan/shmate/releases/latest">Son sürüm</a> ·
  <a href="LICENSE">MIT</a>
</p>

![Örnek verilerle Linux demosu. cd src ile dosya listesi değişiyor, Ctrl+G ardından 4 ile Disk açılıyor.](docs/references/shmate.gif)

## Hızlı başlangıç

**Linux ve macOS · x86-64 veya ARM64** · Yerel terminalinde veya SSH ile bağlandıktan sonra [son kararlı sürümü](https://github.com/slymanmrcan/shmate/releases/latest) normal kullanıcı olarak kur. Bu komut [kurulum betiğini](https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh) doğrudan çalıştırır. Betik arşivi sürümün `SHA256SUMS` listesiyle karşılaştırır.

```sh
curl -qfsS https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh | sh -s -- --release
```

<details>
<summary>Betiği çalıştırmadan önce doğrulamak istiyorum</summary>

```sh
sh -eu <<'INSTALL'
url=https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh
file=$(mktemp)
trap 'rm -f -- "$file"' EXIT
curl -qfsS --proto '=https' --max-time 60 "$url" -o "$file"
if command -v sha256sum >/dev/null 2>&1; then
  hash=$(sha256sum < "$file")
else
  hash=$(shasum -a 256 < "$file")
fi
[ "${hash%% *}" = 6521c0c9ecd57935491d427f34cdb21a56330439eb5ffe7985163abe3151f454 ]
sh "$file" --release
INSTALL
```

Bu komut, indirilen betiğin SHA-256 değerini kontrol eder. Sağlama toplamı tek başına yayıncının kimliğini doğrulamaz. İki yöntem için de `sh`, `curl`, gzip destekli `tar`, `awk` ve `sha256sum` veya `shasum` gerekir. Kurulum dizinini değiştirmek için `SHMATE_INSTALL_DIR` değişkenine mutlak bir yol ver.

</details>

**Hemen açmak için** `"$HOME/.local/bin/shmate"` çalıştır. `sudo` gerekmez.

**Her SSH girişinde açılsın mı?** Bash veya Zsh kullanıyorsan sunucuda bir kez çalıştır. Bu seçenek etkileşimli kabuk açar.

```sh
"$HOME/.local/bin/shmate" --enable-ssh
```

Mevcut bağlantıyı açık tutup ikinci bir SSH oturumunda dene. [Otomatik açılışı kapatmak](#ssh-girişinde-otomatik-başlatma) için `"$HOME/.local/bin/shmate" --disable-ssh` çalıştır.

### PATH ayarı

Betik, shmate’i varsayılan olarak kendi program dizinine (`$HOME/.local/bin`) kurar. Örneğin `ubuntu` kullanıcısı **Installed /home/ubuntu/.local/bin/shmate** mesajını görür. Bu kurulum için `sudo` gerekmez. Betik diğer kullanıcıların programlarına veya kabuk profillerine dokunmaz.

**Şu anki oturumda** komut bulunamıyorsa çalıştır.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

**Yeni SSH oturumlarında** bu ayar kendiliğinden kalıcı olmaz. Bazı sistemler girişte `~/.local/bin` dizinini zaten ekler. İkinci bir SSH bağlantısı açıp önce kontrol et.

```sh
command -v shmate
```

Kurulu dosyanın yolunu görüyorsan başka işlem gerekmez. Çıktı yoksa kurulumun gösterdiği kalıcı ayar komutunu **bir kez** çalıştır. Örneğin Bash giriş profilin `~/.profile` ise şu komutu kullan.

```sh
printf '\n%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.profile
```

Tekrar bağlanıp `shmate --version` ile doğrula. Bash girişte sırasıyla `~/.bash_profile`, `~/.bash_login` ve `~/.profile` dosyalarından okuyabildiği ilkini kullanır. Betik bu dosyayı, Zsh içinse `~/.zshrc` veya `$ZDOTDIR/.zshrc` dosyasını önerir. Özel kurulumda `$HOME/.local/bin` yerine seçtiğin dizini kullan.

**Canlı sunucuda** salt okunur panelleri aç. **PROD** etiketi oturum boyunca görünür. v0.2.0 veya daha yenisini kullan. **v0.1.0 bu seçeneği yok sayıp kabuk açar.**

```sh
shmate --production
```

PATH ayarını atladıysan `"$HOME/.local/bin/shmate" --production` çalıştır. Komut yazabileceğin etkileşimli kabuk için en az 80×24 boyutunda bir terminalde `shmate` kullan.

## Güncelleme

### v1.1.0 ve üzeri

Betikle kurduysan sunucuda aynı kullanıcıyla, `sudo` kullanmadan güncelle. Ardından shmate’i kapatıp yeniden aç.

```sh
shmate update
shmate --version
```

<details>
<summary>Güncelleme izin hatası veriyor (directory writable by group or others)</summary>

`refusing to update in a directory writable by group or others` hatasını görürsen önce `command -v shmate` ile kurulum yolunu kontrol et.

Yol `$HOME/.local/bin/shmate` ise ve klasörü yalnızca sen kullanıyorsan grubun ve diğer kullanıcıların klasöre yazma iznini kaldırıp tekrar dene.

```sh
chmod go-w "$HOME/.local/bin" && "$HOME/.local/bin/shmate" update
```

Paylaşılan klasörlerin veya sistem dizinlerinin izinlerini değiştirme. Kişisel kurulumlarda `shmate` dosyası sana ait olmalı. Dosya ve klasör için yazma izni yalnızca sahibinde olmalı.

</details>

shmate açılışta veya arka planda güncelleme aramaz. Yalnızca `shmate update` GitHub’dan sürüm bilgisi ister. Daha yeni bir kararlı sürüm varsa uygun paketi indirir, SHA-256 değerini, sürümü ve platformu doğrular. Çalıştırdığın dosyayı aynı yerde değiştirir. İndirme veya doğrulama başarısız olursa eski dosya korunur. Açık oturumlar eski sürümle devam eder. Yeni sürümü bir sonraki açılışta kullanırsın.

- **Homebrew** ile kurduysan `brew update && brew upgrade slymanmrcan/shmate/shmate` kullan.
- **İnternete kapalı sunucuda** yeni sürümün `install.sh`, `SHA256SUMS` ve uygun `.tar.gz` dosyasını aynı dizine aktar. Bu dizinde `sh ./install.sh --from-dir .` çalıştır. Geri dönmek için önceki güvenilir paketle tekrarla. SSH otomatik başlatmayı açtıysan v1.0.0’a dönmeden önce `shmate --disable-ssh` çalıştır.
- **Özel dizinde** `shmate update` çalıştırdığın dosyanın yolunu kullanır. Betikle tekrar kurarken aynı `SHMATE_INSTALL_DIR` değerini ver.

### v1.0.0’dan güncelleme

v1.0.0’da `shmate update` yok. Kurulum betiğini kullandıysan sunucuda aynı kullanıcıyla aşağıdaki komutları bir kez çalıştır. Eski sürümü kaldırmana veya `sudo` kullanmana gerek yok. Betik `~/.local/bin/shmate` dosyasını değiştirir. Ayarların ve SSH profilin korunur.

```sh
curl -qfsS https://raw.githubusercontent.com/slymanmrcan/shmate/685ba76abd38e09dabd05e5c745cea3be6341235/install.sh | sh -s -- --release
"$HOME/.local/bin/shmate" --version
```

Sürümü doğruladıktan sonra canlı sunucuda `"$HOME/.local/bin/shmate" --production` ile aç. Güncelleme SSH girişinde otomatik başlatmayı etkinleştirmez.

## Diğer kurulum yöntemleri

<details>
<summary>Homebrew ile kurulum</summary>

Projenin kendi [Homebrew formülünü](Formula/shmate.rb) güvenilir olarak işaretlemeden önce incele. Homebrew sürümün `brew trust` desteklemiyorsa ikinci komutu atla.

```sh
brew tap slymanmrcan/shmate https://github.com/slymanmrcan/shmate.git
brew trust --formula slymanmrcan/shmate/shmate
brew install slymanmrcan/shmate/shmate
```

Kurulumdan sonra `shmate` veya `shmate --production` ile aç.

</details>

**macOS veya Linux’ta kaynaktan çalıştırma** · Go 1.26.0 veya daha yeni bir sürüm kullan.

```sh
go run github.com/slymanmrcan/shmate/cmd/shmate@latest
```

<details>
<summary>Go ile kurulum veya internete kapalı sunucuya aktarım</summary>

Güncel kaynak kodunu kurmak için proje dizininde `make install` çalıştır. Son yayımlanan sürüm için `GOBIN="$HOME/.local/bin" go install github.com/slymanmrcan/shmate/cmd/shmate@latest` kullan. Güncellemek için komutu tekrarla, kaldırmak için kurduğun dosyayı sil.

Linux için kendi bilgisayarında derle. `user@server` yerine SSH adresini yaz ve sunucunun mimarisini seç (`amd64` veya `arm64`).

```sh
make build-linux
ssh user@server 'mkdir -m 700 shmate-demo' &&
  scp bin/shmate-linux-amd64 user@server:shmate-demo/shmate &&
  ssh -t user@server '~/shmate-demo/shmate'
```

Paketle kurmak için `make package-linux` çıktısındaki `install.sh`, `SHA256SUMS` ve uygun arşivi aynı dizine aktar. Sunucuda `sh ./install.sh --from-dir .` çalıştır.

</details>

## Hemen dene

1. shmate içinde `cd /tmp` çalıştır. **Files** da aynı dizine geçer.
2. `echo merhaba` yaz, Enter’a basma. **Ctrl+G** tuşlarına basıp bırak, ardından **4** ile Disk’i aç. **Ctrl+G** ardından **3** ile Ports’a dön.
3. **Enter**’a bas. Yazdığın komut çalışır. Çıkmak için **Ctrl+Q** tuşlarına bas ve **Y** ile onayla.

Etkileşimli mod `$SHELL` veya `/bin/sh` ile yeni bir giriş kabuğu açar. Yazdığın ve yapıştırdığın komutlar hesabının yetkileriyle çalışır. Çıkış, çalışan işleri yarıda kesebilir. shmate arka plan servisi gerektirmez ve ağ portu açmaz.

**SSH giriş mesajı (MOTD)** · Etkileşimli SSH oturumlarında shmate ilk komut satırından önce `/run/motd.dynamic` ve `/etc/motd` dosyalarındaki hazır mesajları gösterir. Aynı mesajı iki kez göstermez, giriş betiklerini kendisi çalıştırmaz. `~/.hushlogin` varsa mesajı atlar. Mesajı tekrar okumak için terminalde **Ctrl+G**, ardından **m** tuşuna bas. **PgUp/PgDn** ile kaydır, **Esc** ile geri dön. **m** tuşuna başka bir kısayol atadıysan o kısayol önceliklidir.

## Salt okunur modlar

`--safe` ve `--production` başlangıç dizinini gösterir, yapıştırılan metni yok sayar ve kabuk veya PTY açmaz. **PROD** etiketini sen seçersin. **r** ile yenile, **Tab** ile panele geç, **Esc** ile özete dön. **q** ardından **Y** ile çık.

## Ghostty’de paneller açıkken kopyalama

Mac’te Ghostty 1.4 ve `Match sessiontype` destekleyen OpenSSH ile ana terminal kendi geçmişini korur. Sağdaki Files ve System ile alttaki Ports, Disk ve Commands ayrı bölmelerde çalışır. Ana terminal odaktayken **⌘A → ⌘C** (PC klavyesinde **Win+A → Win+C**) o bölmenin metnini kopyalar. Geçmişteki eski komutlar da seçime girebilir.

**Bir kez ayarla.** Bu sürümü Mac’te kalıcı bir konuma ve Linux sunucuda `~/.local/bin/shmate` yoluna kur. Mac’te aşağıdaki komutta `sunucum` yerine normalde yazdığın SSH adını veya adresini, kullanıcı kısmı olmadan kullan.

```sh
shmate --enable-ghostty sunucum
```

Sonrasında her zamanki `ssh sunucum` veya `ssh kullanıcı@sunucum` yeterli. macOS ilk seferde Ghostty’yi yönetmek için izin isteyebilir. Ana kabukta `cd` yaptığında Files dizini izler. Alt bölmedeki sekmelere tıkla veya o bölmede **Tab** kullan. Panel kısayolları sadece ilgili bölme odaktayken çalışır. Paneller salt okunurdur, dosya önizlemesi kapalıdır. `exit` ile kabuktan çıkınca iki panel de kapanır.

Mac’te geri almak için `shmate --disable-ghostty sunucum` çalıştır. Bu seçenekler yalnızca seçilen ad için `~/.ssh/config` dosyasındaki shmate kuralını yönetir. Sunucudaki `--enable-ssh` ayarı gerekmez. Varsa bu girişte atlanır. Linux’ta Bash veya Zsh, aynı bağlantıda üç oturuma izin veren OpenSSH ve aynı kullanıcının kabuk dizinine erişebilen `/proc` gerekir. [SSH ayarları ve sınırlar](SECURITY.md#native-ghostty-splits).

## Kısayollar

**Çıkmak için** **Ctrl+G**’ye basıp bırak, ardından **q** ve **y** tuşlarına bas. Panelde veya salt okunur modda **q** ve **y** yeterli. **Esc** veya **Enter** çıkışı iptal eder. SSH girişinde otomatik açıldıysa shmate kapanınca ilk kabuğuna dönersin.

Alt çubukta **Ctrl+Q Quit** görüyorsan doğrudan **Ctrl+Q** ile çıkış isteyebilirsin. Fareyle çıkmak için **Ctrl+G** menüsünde **Quit**’e, ardından **Y Quit** veya **Cancel**’a tıkla.

**Metin seçmek için** kabuk odaktayken fareyle sürükle ve terminalinin kopyalama kısayolunu kullan (Mac’te **⌘C**). Paneller açık kalabilir. **Ctrl+G** ile panel tıklamaları etkinleşir. Menüden veya panelden **Esc** ile kabuğa dönünce yeniden metin seçebilirsin. Birden çok satır seçtiğinde sağ panel de seçime girebilir.

**Sadece görünür ekranı paneller olmadan kopyalamak için** komut satırında (veya **Ctrl+G** ardından **[** ile geçmişe bakarken) **Ctrl+G**’ye basıp bırak, ardından **c**’ye bas veya **Copy**’ye tıkla. shmate yalnızca o an terminal ekranında görünen satırları panoya kopyalar (OSC 52 destekleyen terminallerde) ve panelleri, alt çubuğu ve eski geçmişi gizleyerek sadece o ekranı gösterir. Terminalinin **Tümünü Seç** ve **Kopyala** kısayollarını kullanabilir veya fareyle istediğin satırları seçebilirsin. **Esc** ile aynı kabuğa dön. Eski scrollback ve dış terminal geçmişi seçime girmez.

**tmux ve diğer programlarla kullanım** · Terminal odaktayken **Ctrl+B** ve **Ctrl+A** serbest. shmate ön planda başka bir program algıladığında **Ctrl+Q** ve terminalin ayrı ilettiği **Ctrl+rakam** tuşlarını da o programa bırakır. shmate menüsü için **Ctrl+G**’ye bir kez, içerideki programa Ctrl+G göndermek için iki kez bas. Normal kabuğa Ctrl+Q göndermek için **Ctrl+G** ardından **Ctrl+Q** kullan. Dışarıdaki bir program Ctrl+G’yi yakalıyorsa [ayarlardan](config.example.json) `shortcuts.menu` değerini kullanılmayan bir tuşa değiştir.

**Ctrl+G** ile menüyü aç, ardından bir tuşa bas veya panel adına tıkla. Files ve System sağda açılır. Ports, Disk ve Commands alt bölmeyi paylaşır.

Alt bölmenin sekmelerine tıklayarak yazdığın komutu kaybetmeden panel değiştirebilirsin. Açık sekmeye tıklamak o panele odaklanır. Ayırıcı satır, System açıkken CPU ve RAM kullanımını, Files veya Disk açıkken geçerli dizinin bulunduğu diskin doluluğunu gösterir. Yeterli alan varsa System’de son sekiz CPU ve RAM ölçümünü de görebilirsin.

| Tuş | İşlem |
| --- | --- |
| `1` Files | Boyut, izin ve sahip bilgileriyle en fazla 256 öğe göster. Enter ile klasöre gir, `h` ile üst dizine çık. |
| `2` System | Makine, işletim sistemi, yerel IP, işlemci, RAM ve kabuk bilgilerini gör. Linux’ta yük, çalışma süresi, güncellemeler ve yeniden başlatma durumu da görünür. |
| `3` Ports | Dinleyen TCP ve uzak uca bağlı olmayan UDP soketlerini gör. En fazla 256 satır gösterilir. |
| `4` Disk | Bağlı dosya sistemlerinin doluluk çubuklarını, kullanılan/boş/toplam alanını gör ve `c` ile bağlama yolunu kopyala. |
| `5` Commands | Linux komut örneklerine göz at. Seçtiğin komut kabuğa gönderilmez. |
| `Tab`, `r`, `x`, `d` | Odağı değiştir, görünür panelleri yenile, etkin paneli kapat veya ayrıntı düzeyini değiştir. |
| `z`, `0` | Panelleri gizle veya geri getir, açılış düzenine dön. |
| `v`, `h`, `s` | Sadece Files’ı, alt paneli veya sağdaki iki paneli göster. |
| `[`, `Ctrl+G`, `q` | Geçmişte gez (`/` geçmişi ve canlı ekranı arar, `n`/`N` daha eski/yeni eşleşme, `Ctrl+G c` ekranı kopyala), kabuğa Ctrl+G gönder veya çık. |

Panelde **Tab** veya **Shift+Tab** ile panel değiştir, oklarla veya **j/k** ile kaydır, **Esc** ile geri dön. Alt çubukta **Ctrl + number** yazıyorsa **Ctrl+1–5**, **Ctrl+9** ve **Ctrl+0** doğrudan çalışır. Terminal 80×24’ün altına düşerse paneller yeniden büyütene kadar gizlenir.

### Dosya önizleme ve canlı veriler

- **Files** gecikmeli dizin değişikliklerini de takip eder. Etkileşimli modda **Ctrl+G**, ardından **Tab** ve **1** ile Files’a geç. Normal bir metin dosyası seçip **Enter** ile ilk 64 KiB’ı görüntüle. **j/k**, **PgUp/PgDn** veya **g/G** ile gezin. İlk **Esc** listeye, ikinci **Esc** kabuğa döner. Bir klasörde veya klasöre giden bağlantıda **Enter** ile içine gir, **h** veya **Backspace** ile üst dizine çık. Yolun yanında `[browse]` görünür, kabuğun bulunduğu dizin değişmez. **Esc** veya bir sonraki `cd`, Files’ı yeniden kabuğun dizinine getirir. Listede **/** ile ada göre filtrele (**Enter** uygular, **Esc** temizler), **.** ile gizli dosyaları (dotfiles) gizle/göster, **c** ile seçili tam yolu panoya kopyala (OSC 52) veya etkileşimli modda **i** ile seçili adı (gezinirken tam yolu) güvenli tırnaklayarak **Enter basmadan** komut satırına ekle. Önizlemede sembolik bağlantılar, özel dosyalar, sıfır baytı içeren veya geçersiz UTF-8 metinler açılmaz. Önizlemede hassas bilgiler görünebilir. Her iki salt okunur modda da dosya içeriği gizli kalır, klasör gezintisi ve komut satırına ekleme kapalıdır.
- **System** işlemci ve RAM kullanımını iki saniyede bir yeniler. Linux’ta işlemci yüzdesi ardışık iki ölçümden hesaplanır, ilk ölçümde `--` görünür. macOS’ta `/usr/sbin/iostat` ile bir saniyelik örnek alınır.
- **IP** için yerel ağ arayüzlerinden biriyle eşleşen SSH sunucu adresi önceliklidir. **UPDATES** sayısı Ubuntu’nun `/var/lib/update-notifier/updates-available` dosyasından okunur. Sayı okunamazsa veya metin tanınmazsa `-` görünür. **REBOOT** için `/run/reboot-required` dosyasının varlığı kontrol edilir. Bu kontroller ağ isteği göndermez ve paket yöneticisi çalıştırmaz.
- **Ports** üç saniyede bir yenilenir. **Ctrl+G**, ardından **Tab** ve **3** ile paneli seçerek soketin hangi adreslerde dinlediğini, görülebilen süreçlerin adlarını ve PID’lerini incele. **/** ile port, adres, protokol, kapsam veya süreç adına göre filtrele; **c** ile seçili adresi panoya kopyala (OSC 52). `-` işareti süreç bilgisinin bulunamadığını gösterir. Aynı adres ve portu birden fazla süreç paylaşabilir. İzinler, tarama sınırları veya ölçüm sırasında kapanan süreçler nedeniyle liste eksik kalabilir.
- **Disk** doluluğu `df` gibi hesaplar. root için ayrılan alan boş sayılmaz, birden fazla yere bağlanan aygıt bir kez listelenir. Bir saniye içinde yanıt vermeyen ağ diski **not responding** olarak görünür.
- **Commands** salt okunur Linux komut rehberi sunar. **/** ile komut, kategori veya açıklamaya göre filtrele; **c** ile seçili komutu panoya kopyala (OSC 52). Komutlar kabuğa kendiliğinden gönderilmez.

Zen modu dahil, ilgili panel gizliyken otomatik kontroller durur.

Alt çubukta SSH oturumları **SSH** etiketiyle görünür. Listeye odaklandığında seçili sırayı ve toplamı görürsün. Ports’ta **LOCAL** yerel geri döngü adresini, **ANY** ilgili adres ailesindeki tüm arayüzleri, **BOUND** belirli bir adresi gösterir. Dosyayı, portu veya komut örneğini tıklayarak seçebilirsin. Fare tekerleği odaklandığın listeyi veya önizlemeyi kaydırır. Tıklama dosya açmaz ve komut çalıştırmaz.

### SSH girişinde otomatik başlatma

Bu seçenek varsayılan olarak kapalıdır. **Etkileşimli kabuk açar.** Salt okunur izleme için `shmate --production` kullan. Otomatik başlatmayı istiyorsan sunucuda SSH ile kullandığın hesapta aşağıdaki komutu bir kez çalıştır. Farklı bir dizine kurduysan yolu değiştir.

```sh
"$HOME/.local/bin/shmate" --enable-ssh
```

Mevcut bağlantıyı açık tutup ikinci bir terminalden `ssh user@server` ile dene. shmate’i kapattığında ilk giriş kabuğuna dönersin. Normal uzaktan komutlar, SCP, SFTP ve yerel terminalde otomatik açılmaz. Tek seferliğine atlamak için `ssh -t user@server 'env SHMATE_DISABLE=1 "$SHELL" -il'` kullan. Otomatik başlatmayı kaldırmak için sunucuda şu komutu çalıştır.

```sh
"$HOME/.local/bin/shmate" --disable-ssh
```

`expected a regular profile owned by this user` hatası alırsan mesajdaki profil dosyasını kontrol et. Dosya sana ait olmalı, sembolik veya sabit bağlantı olmamalı ve grup veya diğer kullanıcılar dosyaya yazamamalı. Hata kendi `~/.profile` dosyanı gösteriyorsa ve tek sorun yazma izinleriyse `chmod go-w "$HOME/.profile"` çalıştırıp komutu tekrar dene.

Kurulum `$SHELL` değerine bakar. Bash için sırayla `~/.bash_profile`, `~/.bash_login` ve `~/.profile` dosyalarından mevcut olan ilkini kullanır. Hiçbiri yoksa `~/.profile` oluşturur. Zsh için dışa aktarılmış `ZDOTDIR` dizinindeki, bu değişken yoksa ev dizinindeki `.zlogin` dosyasını kullanır. Değişen dosyanın yolunu ekrana yazar. Çalıştırılabilir dosyanın tam yolunu kaydettiği için dosyayı taşırsan etkinleştirme komutunu tekrarla. shmate kendi giriş kabuğunu açtığından profildeki diğer komutlar iki kez çalışabilir. Tekrarı önlemek için `SHMATE_ACTIVE` değişkenini kontrol edebilirsin. [Güvenlik notları](SECURITY.md#operating-boundaries).

## Açılış düzeni

[Örnek ayarları](config.example.json) `~/.config/shmate/config.json` dosyasına kopyalayıp shmate’i yeniden başlat. Disk ile açmak için `"bottom": "disk"` kullan. Kısayolları `shortcuts` altında değiştirebilirsin. Çıkış onayı varsayılan olarak açık.

Kabukta metin seçmek ve **Ctrl+G** ile panellere tıklamak için ayar dosyanda `mouse` satırı varsa kaldır. `"mouse": true` kabuk odaktayken de tıklamaları shmate’e gönderir ve fareyle metin seçimini engeller. `"mouse": false` fareyi menüde ve panellerde de terminale bırakır.

<details>
<summary>Yenileme, veri kaynakları ve sınırlar</summary>

Paneller açılınca veya sen istediğinde yenilenir. Files ve Disk görünürken dizin değişmese bile iki saniyede bir yenilenir. Kabukta Enter’a bastıktan kısa süre sonra da yenilenir. Yalnızca Disk açıksa dosyalar listelenmez. Linux’ta `/proc` verileri konteyner içinde ana makinenin kaynaklarını gösterebilir. macOS’ta kabuk dizini ve görünür soketler için `/usr/sbin/lsof` kullanılır. RAM tahmini için `sysctl` ile okunan fiziksel bellekten boş ve dosya önbelleğine ayrılan sayfalar düşülür.

`256+` ve `Partial list` listenin eksik olduğunu belirtir. Soket verisi Linux’ta tablo başına, macOS’ta sorgu başına 1 MiB ile sınırlıdır. Hesabın bazı soketleri göremeyebilir. Listelenen bir port internete açık olmayabilir. Erişim yetkilerini genişletme.

</details>

[SSH test kapsamı](docs/ROADMAP.md#step-6--linux-and-ssh-coverage) · [Katkı rehberi](CONTRIBUTING.md) · [Güvenlik](SECURITY.md) · [MIT lisansı](LICENSE)
