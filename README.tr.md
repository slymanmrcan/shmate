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

Varsayılan ayarlarla en az 80×24 boyutunda bir terminalde dört bölme açık gelir. Sol üstte komut yazmaya başlayabilirsin. Sağda Dosyalar ve Sistem, terminalin altında Linux’ta Portlar, macOS’ta Disk görünür.

1. `cd internal/app` komutunu çalıştır. Dosya listesi yeni dizini gösterir.
2. Alt çubuktaki **Files** adına tıklayarak dosya panelini açıp kapat. Paneli başlığındaki **[×]** ile de kapatabilirsin. Klavyeyle kullanırken alt çubukta **Ctrl + number** görüyorsan **Ctrl+1**, diğer durumda **Ctrl+G** ardından **1** kullan.
3. Panel başlığına tıkla veya **Ctrl+G** ardından **Tab** ile panele geç. **Tab** ile sonraki açık panele git. Terminale dönmek için terminale tıkla veya **Esc** tuşuna bas.
4. **Hide** ile terminali büyüt. **Restore** yalnızca açık bıraktığın panelleri geri getirir.
5. **Ctrl+G** ardından **q** tuşuna bas. shmate ve içindeki kabuk doğrudan kapanır.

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

## Açılış düzeni

shmate, çalıştığı makinedeki `~/.config/shmate/config.json` dosyasını açılışta bir kez okur. Dosya yoksa dört bölmeli düzeni kullanır. Ayar dosyasını kendiliğinden oluşturmaz veya değiştirmez.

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

Belirtmediğin alanlar varsayılan değerlerini korur. Sadece terminalle başlamak için iki alanı da `false`, `bottom` alanını `"none"` yap. Geçersiz ayarlar varsa shmate kabuğu başlatmadan önce hatayı ve dosyanın yolunu gösterir. Değişiklikleri uygulamak için shmate’i yeniden başlat.

## Çıkış ve kısayol ayarları

Aynı JSON dosyasında `confirm_quit` ve `shortcuts` alanlarını kullanabilirsin. Örneğin menüyü **Ctrl+O**, çıkışı **e**, Dosyalar’ı **f** yapmak için şu ayarlar yeterli.

```json
{
  "confirm_quit": false,
  "shortcuts": {
    "menu": "ctrl+o",
    "quit": "e",
    "files": "f"
  }
}
```

- Varsayılan `confirm_quit` değeri `false`. Menüde veya panel odaktayken çıkış tuşu oturumu hemen kapatır. Terminalde tek başına yazdığın harfler kabuğa gider. Onay istersen `true` kullan. Bu durumda **Y** ile çıkabilir, **Esc** veya **Enter** ile vazgeçebilirsin.
- `menu` için `ctrl+harf` kullan. Terminalde başka tuşlarla karışabilen H, I, J ve M desteklenmez. Menü tuşuna iki kez basarsan tuş kabuğa iletilir.
- `shortcuts` içindeki diğer kısayollar tek bir görünür ASCII karakteri alır. `focus` için ayrıca `"tab"` geçerlidir. Panel seçimi, çıkış, yenileme ve kapatma tuşları panelde doğrudan da çalıştığından gezinmeye ayrılan `j`, `k`, `g`, `G` ile çakışamaz.
- **Ctrl+rakam** kısayollarını `direct_shortcuts` ile ayrıca ayarlayabilirsin. Örneğin `"direct_shortcuts": {"files": "ctrl+6", "hide": ""}` Dosyalar’ı **Ctrl+6** tuşuna taşır, gizleme kısayolunu devre dışı bırakır. Menü tuşların aynı kalır.
- Fare varsayılan olarak açık. Terminalin kendi metin seçimini kullanmak için `"mouse": false` ayarla. Pencere 80×24’ün altına indiğinde shmate fareyi otomatik olarak serbest bırakır.
- [Örnek dosyada](config.example.json) tüm kısayollar yer alır. Yalnızca değiştirdiklerini yazabilirsin. Aynı tuşu iki işleme atarsan shmate çakışmayı bildirir. Aşağıdaki tablolar varsayılanları, ekran ise seçtiğin tuşları gösterir.

## Paneller

| Ctrl+G sonrası | Panel | Gösterilen bilgiler |
| --- | --- | --- |
| **1** | Files | Çalışma dizinindeki en fazla 256 girdinin adı ve üst verileri. Klasörler önce gelir ve `/` ile biter. `256+` işareti listenin eksik olduğunu gösterir. Ayrıntı düzeyini değiştirerek izinleri ve sayısal kullanıcı kimliklerini görebilirsin. |
| **2** | System | Makine adı, işletim sistemi, mimari, mantıksal işlemci sayısı, renk profili, kabuk, terminal boyutu ve işlem kimliği. Linux’ta ayrıca tahmini kullanılan/toplam RAM, 1/5/15 dakikalık yük ortalamaları ve çalışma süresi. |
| **3** | Ports | Linux’ta IPv4 ve IPv6 üzerinde dinleyen yerel TCP soketleri ve bir uzak uca bağlı olmayan UDP soketleri. Bir adresin listelenmesi o porta internetten erişilebildiğini göstermez. |
| **4** | Disk | Çalışma dizininin bulunduğu dosya sisteminde kullanılan, kullanılabilir ve toplam alan. Alt dizinler taranmaz. |
| **5** | Commands | Sabit Linux komut rehberi. Bir satır seçmek komutu terminale göndermez veya çalıştırmaz. Komutu yazmadan önce risk işaretlerini incele. |

**Yenileme.** Veriler panel açıldığında okunur. Görünen panelleri **Ctrl+G** ardından **r** ile yenile. Panel odaktaysa doğrudan **r** yeterli. Files ve Disk, terminalde Enter’a bastıktan kısa süre sonra da güncellenir. Uzun süren bir komuttan sonra elle yenile. Gizli paneller düzenli sorgu yapmaz.

**Sınırlar.** Çalışma dizini Linux’ta `/proc/<pid>/cwd`, macOS’ta `/usr/sbin/lsof` ile bulunur. Linux’ta `/proc` verileri konteynerin içinde ana makinenin kaynaklarını yansıtabilir. Okunamayan ölçümler `-` ile gösterilir. Ports, geçerli ağ ad alanında her soket tablosundan en fazla 1 MiB okur ve toplamda en fazla 256 satır gösterir. `Partial list` sınır aşıldığını, tablo eksikliğini veya okunamayan satırları belirtir. `Socket data unavailable` hiçbir tablonun okunamadığı anlamına gelir. Portların hangi sürece ait olduğu ve sürekli izleme bu sürümde yoktur.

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
| **q** | shmate’i ve kabuğu hemen kapat. |

**Panelde** Tab ve Shift+Tab ile açık paneller arasında gez. 1–5 ile istediğin paneli aç ve seç. Listelerde oklar veya j/k ile gez, g/G ile başa veya sona git. **x** paneli kapatır, **Esc** veya **Ctrl+C** terminale döner. **q** uygulamadan çıkar.

80 sütun veya 24 satırın altında paneller gizlenir. Pencereyi büyüttüğünde yalnızca açık bıraktıkların geri gelir. Kabukta `exit` yazarak veya boş komut satırında **Ctrl+D** ile de çıkabilirsin.

## Sorun giderme

- Doğrudan SSH komutuyla başlatıyorsan `ssh -t user@server '~/.local/bin/shmate'` ile etkileşimli terminal ayır.
- shmate’in zaten çalıştığı uyarısını alırsan önce `exit` ile çık veya yeni bir terminal sekmesi aç. İç kabukta `SHMATE_ACTIVE=1` ayarlanır.
- **Renkler görünmüyorsa** System panelindeki `COLORS` satırına bak. `Monochrome` yazıyorsa shmate’i açtığın terminalde `NO_COLOR=1` veya `TERM=dumb` ayarlı olabilir. 256 renk destekleyen bir terminalde proje dizininden `env -u NO_COLOR TERM=xterm-256color ./bin/shmate` ile tek oturumluk deneme yapabilirsin. İç kabuk her zaman `TERM=xterm-256color` kullanır. ASCII çizgiler için `LC_ALL=C` kullan.
- Bir panel veri okuyamıyorsa platformu ve erişim kısıtlarını kontrol et. Paneli doldurmak için yetkileri genişletme.

[Katkı rehberi](CONTRIBUTING.md) test ve derleme adımlarını, [yol haritası](docs/ROADMAP.md) tamamlanan ve planlanan özellikleri açıklar.

shmate [MIT lisansı](LICENSE) ile dağıtılır. Kopyalarda veya yazılımın önemli bölümlerinde telif ve izin bildirimini koru. Linux arşivlerine üçüncü taraf lisansları ve bildirimleri de eklenir.
