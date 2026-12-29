class Shmate < Formula
  desc "Terminal panels for files, ports and system stats in an SSH session"
  homepage "https://slymanmrcan.github.io/shmate/"
  version "1.2.6"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-arm64.tar.gz"
      sha256 "12d7ad3eeea19a9dbbec59a0b4a9fbac6b7adc9b486db9159c140057ea9650df"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-amd64.tar.gz"
      sha256 "94e645ddfa7b60506357fcd3c5fa95962536f9076d2c3964f94d33e6b18c9d9a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-arm64.tar.gz"
      sha256 "9a043d118337f2b9ca230f95a09b8828ad38c2655a6835b800cac4d9f6324062"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-amd64.tar.gz"
      sha256 "09c9cbb9185fa647abce5648178c1e19e9013b23c986de15c0e59abf4e58f882"
    end
  end

  def install
    bin.install "shmate"
    doc.install "THIRD_PARTY_NOTICES.txt"
  end

  test do
    assert_match "--production", shell_output("#{bin}/shmate --help")
  end
end
