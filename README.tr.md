<h1 align="center">shmate</h1>

<p align="center">
  <strong>Yazdığın komutu silmeden dosyalara, portlara ve RAM kullanımına bak.</strong><br>
  Sunucuya tek dosya kopyala, SSH oturumunda çalıştır. Salt okunur izleme için <code>--production</code> kullan.
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#hızlı-başlangıç">Hızlı başlangıç</a> ·
  <a href="#kısayollar">Kısayollar</a> ·
  <a href="https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0">v0.2.0</a> ·
  <a href="LICENSE">MIT</a>
</p>

![Örnek verilerle Linux demosu. cd src ile dosya listesi değişiyor, Ctrl+G ardından 4 ile Disk açılıyor.](docs/references/shmate.gif)

## Hızlı başlangıç

**Linux x86-64 veya ARM64** · SSH ile bağlanıp [v0.2.0](https://github.com/slymanmrcan/shmate/releases/tag/v0.2.0) sürümünü normal kullanıcı olarak kur. Bu komut [kurulum betiğini](https://raw.githubusercontent.com/slymanmrcan/shmate/v0.2.0/install.sh) doğrudan çalıştırır. Betik arşivi sürümün `SHA256SUMS` listesiyle karşılaştırır.

```sh
curl -qfsS https://raw.githubusercontent.com/slymanmrcan/shmate/v0.2.0/install.sh | sh -s -- --release v0.2.0
```

<details>
<summary>Betiği çalıştırmadan önce doğrulamak istiyorum</summary>

```sh
sh -eu <<'INSTALL'
url=https://raw.githubusercontent.com/slymanmrcan/shmate/7bdc36f1735cfc86ac63b6e82b55430f8a6ebf00/install.sh
file=$(mktemp)
trap 'rm -f -- "$file"' EXIT
curl -qfsS --proto '=https' --max-time 60 "$url" -o "$file"
printf '%s  %s\n' 9e23b5a8e406b2138c67160e1981200d4980fa270ce8b82799657a7e369c26a9 "$file" | sha256sum -c -
sh "$file" --release v0.2.0
INSTALL
```

Bu komut, indirilen betiğin SHA-256 değerini kontrol eder. Sağlama toplamı tek başına yayıncının kimliğini doğrulamaz. İki yöntem için de `sh`, `curl`, gzip destekli `tar`, `awk` ve `sha256sum` gerekir. Kurulum dizinini değiştirmek için `SHMATE_INSTALL_DIR` değişkenine mutlak bir yol ver.

</details>

**Installed** mesajını gördükten sonra en az 80×24 boyutunda bir terminalde etkileşimli kabuğu aç.

```sh
"$HOME/.local/bin/shmate"
```

**Canlı sunucuda** aşağıdaki komutla salt okunur ekranı aç. **PROD** etiketi oturum boyunca görünür. v0.2.0 veya daha yenisini kullan. **v0.1.0 bu seçeneği yok sayıp kabuk açar.**

```sh
"$HOME/.local/bin/shmate" --production
```

**macOS veya Linux’ta kaynaktan çalıştırma** · Bu dal Go 1.26.0+ ile çalışır ve macOS’ta Ports ile RAM desteği sunar. Yayımlanmış v0.2.0’ı kaynaktan derlemek için Go 1.27.5 gerekir. O sürümde Mac’te Disk açılır.

```sh
git clone https://github.com/slymanmrcan/shmate.git
cd shmate && go run ./cmd/shmate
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
3. **Enter**’a bas. Yazdığın komut çalışır. Çıkmak için **Ctrl+G** ardından **q** tuşuna bas ve **Y** ile onayla.

Etkileşimli mod `$SHELL` veya `/bin/sh` ile yeni bir giriş kabuğu açar. Yazdığın ve yapıştırdığın komutlar hesabının yetkileriyle çalışır. Çıkış, çalışan işleri yarıda kesebilir. shmate arka plan servisi gerektirmez ve ağ portu açmaz.

## Salt okunur modlar

`--safe` ve `--production` başlangıç dizinini gösterir, yapıştırılan metni yok sayar ve kabuk veya PTY açmaz. **PROD** etiketini sen seçersin. **r** ile yenile, **Tab** ile panele geç, **Esc** ile özete dön. **q** ardından **Y** ile çık.

## Kısayollar

**Ctrl+G** ardından bir tuşa bas veya panel adına tıkla. Files ve System sağda açılır. Ports, Disk ve Commands alt bölmeyi paylaşır.

| Tuş | İşlem |
| --- | --- |
| `1` Files | Boyut, izin ve sahip bilgileriyle en fazla 256 öğe göster. |
| `2` System | Makine, işlemci, RAM ve kabuk bilgilerini gör. Linux’ta yük ve çalışma süresi de var. |
| `3` Ports | Dinleyen TCP ve uzak uca bağlı olmayan UDP soketlerini gör. En fazla 256 satır gösterilir. |
| `4` Disk | Bulunduğun dosya sistemindeki kullanılan, boş ve toplam alana bak. |
| `5` Commands | Linux komut örneklerine göz at. Seçtiğin komut kabuğa gönderilmez. |
| `Tab`, `r`, `x`, `d` | Odağı değiştir, görünür panelleri yenile, etkin paneli kapat veya ayrıntı düzeyini değiştir. |
| `z`, `0` | Panelleri gizle veya geri getir, açılış düzenine dön. |
| `v`, `h`, `s` | Sadece Files’ı, alt paneli veya sağdaki iki paneli göster. |
| `[`, `Ctrl+G`, `q` | Geçmişe bak, kabuğa Ctrl+G gönder veya çık. |

Panelde **Tab** veya **Shift+Tab** ile panel değiştir, oklarla veya **j/k** ile kaydır, **Esc** ile geri dön. Alt çubukta **Ctrl + number** yazıyorsa **Ctrl+1–5**, **Ctrl+9** ve **Ctrl+0** doğrudan çalışır. Terminal 80×24’ün altına düşerse paneller yeniden büyütene kadar gizlenir.

## Açılış düzeni

[Örnek ayarları](config.example.json) `~/.config/shmate/config.json` dosyasına kopyalayıp shmate’i yeniden başlat. Disk ile açmak için `"bottom": "disk"`, terminalin kendi metin seçimi için `"mouse": false` kullan. Kısayolları `shortcuts` altında değiştirebilirsin. Çıkış onayı varsayılan olarak açık.

<details>
<summary>Yenileme, veri kaynakları ve sınırlar</summary>

Paneller açılınca veya sen istediğinde yenilenir. Files ve Disk, Enter’a bastıktan kısa süre sonra da yenilenir. Linux’ta `/proc` verileri konteyner içinde ana makinenin kaynaklarını gösterebilir. macOS’ta kabuk dizini ve görünür soketler için `/usr/sbin/lsof` kullanılır. RAM tahmini için `sysctl` ile okunan fiziksel bellekten boş ve dosya önbelleğine ayrılan sayfalar düşülür.

`256+` ve `Partial list` listenin eksik olduğunu belirtir. Soket verisi Linux’ta tablo başına, macOS’ta sorgu başına 1 MiB ile sınırlıdır. Hesabın bazı soketleri göremeyebilir. Listelenen bir port internete açık olmayabilir. Erişim yetkilerini genişletme.

</details>

[SSH test kapsamı](docs/ROADMAP.md#step-6--linux-and-ssh-coverage) · [Katkı rehberi](CONTRIBUTING.md) · [Güvenlik](SECURITY.md) · [MIT lisansı](LICENSE)
