<h1 align="center">shmate</h1>

<p align="center">
  <strong>8080 dolu mu? Yazdığın komutu silmeden bir göz at.</strong><br>
  Dosyalar, portlar ve sistem bilgileri terminalinin hemen yanında.
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#hızlı-başlangıç"><strong>Hızlı başlangıç</strong></a> ·
  <a href="#linux-paketleri">Linux paketleri</a> ·
  <a href="#kısayollar">Kısayollar</a> ·
  <a href="https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0">v0.2.0</a> ·
  <a href="LICENSE">MIT</a>
</p>

![Örnek verilerle Linux demosu. cd src ile dosya listesi değişiyor, ardından Ctrl+G menüsünden Disk paneli açılıyor.](docs/references/shmate.gif)

## Hızlı başlangıç

> [!WARNING]
> **[Salt okunur mod](#salt-okunur-modlar) için** aşağıdaki Linux komutunun ilk satırının sonuna `--production` ekle. Aksi halde kurulumdan sonra gerçek bir kabuk açılır. Eski v0.1.0 her iki mod seçeneğini de yok sayıp kabuk açar.

**Linux · x86-64 ve ARM64** — [v0.2.0](https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0) için Git veya Go gerekmez. Sunucuda kullanacaksan önce SSH ile bağlan. Kod bloğunun sağ üstündeki **Kopyala** düğmesiyle tamamını alıp normal kullanıcı olarak terminale yapıştır.

```sh
sh -eu <<'INSTALL' && "${SHMATE_INSTALL_DIR:-$HOME/.local/bin}/shmate"
url=https://raw.githubusercontent.com/slymanmrcan/shmate/7bdc36f1735cfc86ac63b6e82b55430f8a6ebf00/install.sh
file=$(mktemp)
trap 'rm -f -- "$file"' EXIT
curl -qfsS --proto '=https' --max-time 60 "$url" -o "$file"
printf '%s  %s\n' 9e23b5a8e406b2138c67160e1981200d4980fa270ce8b82799657a7e369c26a9 "$file" | sha256sum -c -
sh "$file" --release v0.2.0
INSTALL
```

[Kurulum betiğini incele](https://raw.githubusercontent.com/slymanmrcan/shmate/7bdc36f1735cfc86ac63b6e82b55430f8a6ebf00/install.sh) · [Linux paketlerini gör](https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0)

Sondaki `INSTALL` satırı bloğu kapatır. Komut, betiği belirli bir commit’ten indirir ve çalıştırmadan önce SHA-256 değerini kontrol eder. Betik Linux arşivini sürümdeki `SHA256SUMS` listesiyle karşılaştırır. Varsayılan kurulum dizini `~/.local/bin`. shmate yalnızca kurulum başarılıysa açılır.

Sonraki açılışlarda `"$HOME/.local/bin/shmate"` yazman yeterli. Paneller shmate’in çalıştığı makineyi gösterir. Dört bölmeyi de görmek için en az **80×24** boyutunda bir terminal aç.

**Go 1.27.5+ kurulu macOS veya Linux** — Kalıcı kurulum yapmadan denemek için aşağıdaki komutu kullan. Go kaynak kodu kendi önbelleğine indirip derler.

```sh
go run github.com/slymanmrcan/shmate/cmd/shmate@v0.2.0
```

<details>
<summary>📌 Go ile kalıcı kurulum</summary>

```sh
GOBIN="$HOME/.local/bin" go install github.com/slymanmrcan/shmate/cmd/shmate@latest &&
  "$HOME/.local/bin/shmate"
```

`~/.local/bin` dizini `PATH` içindeyse artık herhangi bir terminalde `shmate` yazabilirsin. Güncellemek için kurulum komutunu tekrarla. Kaldırmak için kurduğun `shmate` dosyasını sil.

</details>

<details>
<summary>🛠️ Kaynaktan derlemek istiyorum</summary>

```sh
git clone https://github.com/slymanmrcan/shmate.git &&
  cd shmate && sh ./install.sh && "$HOME/.local/bin/shmate"
```

Kurulum yapmadan denemek için `make run` kullan. `make install` aynı kurulum betiğini çalıştırır. Betik yalnızca `shmate` dosyasını değiştirir, kabuk ayarlarına dokunmaz. Farklı bir dizine kurmak için `SHMATE_INSTALL_DIR` değişkenine mutlak bir yol ver.

</details>

## Salt okunur modlar

v0.2.0 sürümünü varsayılan dizine kurduktan sonra canlı sunucuda izleme ekranını şu komutla açabilirsin.

```sh
"$HOME/.local/bin/shmate" --production
```

| `~/.local/bin` dizini `PATH` içindeyse | Açılan ekran |
| --- | --- |
| `shmate` | Gerçek komut çalıştıran etkileşimli kabuk ve paneller |
| `shmate --safe` | Kabuk veya PTY açmadan salt okunur özet ve paneller |
| `shmate --production` | Aynı salt okunur ekran ve kalıcı kırmızı **PROD** etiketi. Renkler kapalıyken de etiket görünür. |

İki izleme modu da yapıştırılan metni yok sayar. Files ve Disk, shmate’i başlattığın dizini gösterir. **r** ile görünür panelleri yenile, **Tab** ile panele geç, **Esc** ile özete dön. **q** ve ardından **Y** ile çık. PROD etiketini sen seçersin, uygulama ortamı otomatik algılamaz. Komut çalıştırmak için çıkıp uygulamayı parametresiz başlatman gerekir.

## Kahven soğumadan dene ☕

1. `cd /tmp` yazıp Enter’a bas. Sağdaki **Files** paneli de seninle birlikte dizin değiştirir.
2. `echo merhaba` yaz ama henüz Enter’a basma. <kbd>Ctrl</kbd>+<kbd>G</kbd> tuşlarına basıp bırak, ardından <kbd>z</kbd> tuşuna bas. Paneller gizlenir. Aynı kısayolu tekrarla. Yazdığın satır hâlâ orada.
3. Alt çubuktan **Disk**’e tıkla veya menüyü açıp <kbd>4</kbd> tuşuna bas. Bir panelin başlığına tıklayarak panele geç, <kbd>Esc</kbd> ile terminale dön.
4. İşin bitince <kbd>Ctrl</kbd>+<kbd>G</kbd> ardından <kbd>q</kbd> tuşuna bas. Onay istenirse **Y** ile çık.

> [!IMPORTANT]
> **Etkileşimli mod gerçek bir kabuk açar.** Yazdığın veya yapıştırdığın komutlar hesabının yetkileriyle çalışır. shmate’i kapatırsan çalışan işler yarıda kalabilir. v0.2.0 ile çıkış onayı varsayılan olarak açık.

shmate normal modda etkileşimli bir giriş kabuğu açar. `$SHELL` boşsa `/bin/sh` kullanır. Kabuğun başlangıç dosyaları alıştığın gibi çalışır. shmate ağ portu açmaz, arka plan servisi gerektirmez. Bu sürüm erken önizlemedir. İlk denemeyi normal kullanıcıyla ayrı bir oturumda yap. Gerçek bir Linux sunucusunda uçtan uca SSH doğrulaması henüz tamamlanmadı.

## Linux paketleri

Kurulum için `sh`, `curl`, gzip destekli `tar`, `awk`, `sha256sum` ve standart Linux araçları yeterli. Betiği ve paketleri güvendiğin bir kaynaktan al. Sağlama toplamı dosyanın bütünlüğünü kontrol eder, yayıncının kimliğini doğrulamaz.

- **Güncelleme** — [GitHub Releases](https://github.com/slymanmrcan/shmate/releases) sayfasından `install.sh` dosyasını indirip incele. En son kararlı sürüm için `sh ./install.sh --release`, bu sürüm için `sh ./install.sh --release v0.2.0` çalıştır.
- **Farklı dizin** — Hızlı başlangıçtan önce `export SHMATE_INSTALL_DIR="$HOME/bin"` çalıştırırsan shmate `~/bin` dizinine kurulur ve oradan açılır. Başka bir mutlak yol da verebilirsin.
- **İnternete kapalı sunucu** — Aşağıdaki adımlarla hazır paketi bilgisayarından aktar. Bu yöntemde sunucuda `curl` gerekmez.

<details>
<summary>📦 Bilgisayarımdan sunucuya hazır paket göndermek istiyorum</summary>

Geliştirme bilgisayarında proje dizinine gir. `user@server` yerine kendi SSH adresini yaz.

```sh
make package-linux
ssh user@server 'mkdir -p shmate-setup'
scp bin/install.sh bin/SHA256SUMS bin/shmate-linux-*.tar.gz user@server:shmate-setup/
ssh user@server
```

Sunucuya bağlanınca paketi kurup shmate’i başlat.

```sh
cd ~/shmate-setup && sh ./install.sh --from-dir . && "$HOME/.local/bin/shmate"
```

</details>

## Beş panel, tek terminal

<kbd>Ctrl</kbd>+<kbd>G</kbd> ardından bir rakama bas. Sağda Files ve System durur. Ports, Disk ve Commands terminalin altındaki alanı paylaşır. Açılışta Linux’ta Ports, macOS’ta Disk görünür.

| Tuş | Panel | Ne işe yarar? |
| --- | --- | --- |
| `1` | 📁 **Files** | Bu dizinde ne var? Dosya boyutlarını, izinleri ve sayısal kullanıcı kimliklerini gör. |
| `2` | 🖥️ **System** | Hangi makinedeyim? İşlemci, kabuk, terminal boyutu, renk profili ve işlem kimliğine bak. Linux’ta RAM, yük ve çalışma süresi de var. |
| `3` | 🔌 **Ports** | 8080 dolu mu? Linux’ta dinleyen yerel TCP soketlerine ve bir uzak uca bağlı olmayan UDP soketlerine bak. |
| `4` | 💾 **Disk** | Bu diskte yer kaldı mı? Bulunduğun dosya sistemindeki kullanılan, kullanılabilir ve toplam alanı gör. |
| `5` | 📖 **Commands** | O komutu nasıl yazıyorduk? Linux örneklerine bak. Birini seçmek komutu kabuğa göndermez veya çalıştırmaz. |

**Yenilemek için** <kbd>Ctrl</kbd>+<kbd>G</kbd> ardından <kbd>r</kbd> tuşuna bas. Paneldeysen tek başına <kbd>r</kbd> yeterli. Paneller açıldığında veri okur. Files ve Disk, terminalde Enter’a bastıktan kısa süre sonra da yenilenir. Uzun süren bir işlemden sonra elle yenile. Gizli paneller düzenli sorgu yapmaz.

<details>
<summary>Bu bilgiler nereden geliyor?</summary>

Files en fazla 256 girdi gösterir. Klasörler önce gelir. `256+` işareti listenin eksik olduğunu gösterir. Files ve Disk, çalışma dizinini Linux’ta `/proc/<pid>/cwd`, macOS’ta `/usr/sbin/lsof` ile bulur. Disk alt dizinleri taramadan dosya sisteminin toplamlarını okur.

Linux’ta `/proc` verileri konteynerin içinde ana makinenin kaynaklarını yansıtabilir. Okunamayan ölçümler `-` ile gösterilir. Ports, geçerli ağ ad alanındaki her soket tablosundan en fazla 1 MiB okur ve toplamda en fazla 256 satır gösterir. Bir portun listelenmesi internete açık olduğu anlamına gelmez. `Partial list` sınır aşıldığını, tablo eksikliğini veya okunamayan satırları belirtir. `Socket data unavailable` hiçbir tablonun okunamadığı anlamına gelir. Portların hangi sürece ait olduğu ve sürekli izleme bu sürümde yoktur.

</details>

## Kısayollar

Alt çubukta **Ctrl + number** yazıyorsa **Ctrl+1–5** ile ilgili paneli açıp kapat. **Ctrl+9** panelleri gizler veya geri getirir, **Ctrl+0** açılış düzenini yükler. Açık panellerin altı çizilidir. shmate yalnızca terminalin ayrı bir tuş olarak ilettiği **Ctrl+rakam** birleşimlerini yakalar. Terminal odaktayken düz rakamlar ve **Esc** kabuğa gider. Kısayol sayı yazıyor veya başka bir tuş gibi davranıyorsa menüyü kullan.

**Ctrl+G** her iki durumda da çalışır. Tuşları bırakıp panel adına tıkla, oklarla seçim yapıp **Enter** tuşuna bas veya aşağıdaki kısayollardan birini kullan. **Esc** menüden çıkar. Terminal odaktayken F tuşları doğrudan kabuğa gider.

| Ctrl+G sonrası | İşlem |
| --- | --- |
| **1–5** | İlgili paneli aç veya kapat. Portlar, Disk ve Komutlar aynı alt bölmeyi kullanır. |
| **Tab** | Terminal ile panel arasında geçiş yap. |
| **z** | Açık panelleri gizle veya geri getir. |
| **0** | Bu oturumun açılış düzenini geri yükle. |
| **v**, **h**, **s** | Yalnızca Dosyalar’ı, alt paneli veya sağdaki iki paneli göster. |
| **x**, **d**, **r** | Etkin paneli kapat, ayrıntı düzeyini değiştir veya verileri yenile. |
| **[** | Terminal geçmişini aç. Oklarla veya Page Up/Down ile gez, Esc ile dön. |
| **Ctrl+G** | Kabuğa Ctrl+G gönder. |
| **q** | Çıkış iste. **Y** ile onayla, **Esc** veya **Enter** ile vazgeç. |

**Panelde** Tab ve Shift+Tab ile açık paneller arasında gez. 1–5 ile istediğin paneli aç ve seç. Listelerde oklar veya j/k ile gez, g/G ile başa veya sona git. **x** paneli kapatır, **Esc** veya **Ctrl+C** terminale döner. **q** uygulamadan çıkar.

80 sütun veya 24 satırın altında paneller gizlenir. Pencereyi büyüttüğünde yalnızca açık bıraktıkların geri gelir. Kabukta `exit` yazarak veya boş komut satırında **Ctrl+D** ile de çıkabilirsin.

## Açılış düzeni

Ayarlar `~/.config/shmate/config.json` dosyasında. Örneğin aşağıdaki iki ayar, alt panelde disk kullanımını gösterir ve çıkmadan önce onay ister.

```json
{
  "bottom": "disk",
  "confirm_quit": true
}
```

Değişiklikleri uygulamak için shmate’i yeniden başlat. [Tüm ayarlar](config.example.json)

<details>
<summary>⚙️ Panel, fare ve kısayol ayarları</summary>

Ayar dosyası yoksa dört bölme açılır. shmate ayar dosyasını kendiliğinden oluşturmaz veya değiştirmez.

Düzeni özelleştirmek için [örnek dosyayı](config.example.json) proje dizininden kopyalayabilirsin. Aşağıdaki komutlar mevcut ayarlarını korur.

```sh
mkdir -p "$HOME/.config/shmate"
cp -n config.example.json "$HOME/.config/shmate/config.json"
```

| Alan | Değerler |
| --- | --- |
| `files` | Sağdaki Dosyalar paneli için `true` veya `false`. Varsayılan `true`. |
| `system` | Sağdaki Sistem paneli için `true` veya `false`. Varsayılan `true`. |
| `bottom` | Alt panel için `"ports"`, `"disk"`, `"commands"` veya kapatmak için `"none"`. Varsayılan `"auto"` Linux’ta Portlar’ı, macOS’ta Disk’i açar. |

Belirtmediğin alanlar varsayılan değerlerini korur. Sadece terminalle başlamak için iki alanı da `false`, `bottom` alanını `"none"` yap. Geçersiz ayarlar varsa shmate kabuğu başlatmadan önce hatayı ve dosyanın yolunu gösterir.

### Çıkış ve kısayol ayarları

Aynı JSON dosyasında `confirm_quit` ve `shortcuts` alanlarını kullanabilirsin. Örneğin menüyü **Ctrl+O**, çıkışı **e**, Dosyalar’ı **f** yapmak için şu ayarlar yeterli.

```json
{
  "confirm_quit": true,
  "shortcuts": {
    "menu": "ctrl+o",
    "quit": "e",
    "files": "f"
  }
}
```

- v0.2.0 sürümünde `confirm_quit` varsayılan olarak `true`. Ayar dosyanda açıkça `false` yazıyorsa çıkış yine anında gerçekleşir. Onay yalnızca shmate’in çıkış kısayolu için geçerlidir. Kabuğu `exit` veya Ctrl+D ile kapatmayı ya da SSH bağlantısının kopmasını engellemez.
- `menu` için `ctrl+harf` kullan. Terminalde başka tuşlarla karışabilen H, I, J ve M desteklenmez. Menü tuşuna iki kez basarsan tuş kabuğa iletilir.
- `shortcuts` içindeki diğer kısayollar tek bir görünür ASCII karakteri alır. `focus` için ayrıca `"tab"` geçerlidir. Panel seçimi, çıkış, yenileme ve kapatma tuşları panelde doğrudan da çalıştığından gezinmeye ayrılan `j`, `k`, `g`, `G` ile çakışamaz.
- **Ctrl+rakam** kısayollarını `direct_shortcuts` ile ayrıca ayarlayabilirsin. Örneğin `"direct_shortcuts": {"files": "ctrl+6", "hide": ""}` Dosyalar’ı **Ctrl+6** tuşuna taşır, gizleme kısayolunu devre dışı bırakır. Menü tuşların aynı kalır.
- Fare varsayılan olarak açık. Terminalin kendi metin seçimini kullanmak için `"mouse": false` ayarla. Pencere 80×24’ün altına indiğinde shmate fareyi otomatik olarak serbest bırakır.
- [Örnek dosyada](config.example.json) tüm kısayollar yer alır. Yalnızca değiştirdiklerini yazabilirsin. Aynı tuşu iki işleme atarsan shmate çakışmayı bildirir. Kısayol tabloları varsayılanları, ekran ise seçtiğin tuşları gösterir.

</details>

<details>
<summary>🔧 Sorun giderme</summary>

- Doğrudan SSH komutuyla başlatıyorsan `ssh -t user@server '~/.local/bin/shmate'` ile etkileşimli terminal ayır.
- shmate’in zaten çalıştığı uyarısını alırsan önce `exit` ile çık veya yeni bir terminal sekmesi aç. İç kabukta `SHMATE_ACTIVE=1` ayarlanır.
- **Renkler görünmüyorsa** System panelindeki `COLORS` satırına bak. `Monochrome` yazıyorsa shmate’i açtığın terminalde `NO_COLOR=1` veya `TERM=dumb` ayarlı olabilir. 256 renk destekleyen bir terminalde kurulumdan sonra `env -u NO_COLOR TERM=xterm-256color "$HOME/.local/bin/shmate"` ile tek oturumluk deneme yapabilirsin. İç kabuk her zaman `TERM=xterm-256color` kullanır. ASCII çizgiler için `LC_ALL=C` kullan.
- Bir panel veri okuyamıyorsa platformu ve erişim kısıtlarını kontrol et. Paneli doldurmak için yetkileri genişletme.

</details>

---

[Katkı rehberi](CONTRIBUTING.md) test ve derleme adımlarını, [yol haritası](docs/ROADMAP.md) tamamlanan ve planlanan özellikleri açıklar.

shmate [MIT lisansı](LICENSE) ile dağıtılır. Kopyalarda veya yazılımın önemli bölümlerinde telif ve izin bildirimini koru. Linux arşivlerine üçüncü taraf lisansları ve bildirimleri de eklenir.
