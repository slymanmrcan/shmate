class Shmate < Formula
  desc "Terminal panels for files, ports and system stats in an SSH session"
  homepage "https://slymanmrcan.github.io/shmate/"
  version "1.2.8"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-arm64.tar.gz"
      sha256 "5c510c87be918ed8f77d4613a700b660e855852e9b9ba962b0a22d0c8863e8b4"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-amd64.tar.gz"
      sha256 "4eea93a617c1ca8c040284b783da15397dbda8d4df27bb300d0064ecb27f41a2"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-arm64.tar.gz"
      sha256 "c607c963261942ed06622f6ce609a3f7fa84e77ee972b972e632b3dd3b575ca8"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-amd64.tar.gz"
      sha256 "7c3e8f3c01d8b6aa0acfa73ccad86c045a94a9e6c0de8d4c891e652fa8dac689"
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
