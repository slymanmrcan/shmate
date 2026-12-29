class Shmate < Formula
  desc "Terminal panels for files, ports and system stats in an SSH session"
  homepage "https://slymanmrcan.github.io/shmate/"
  version "1.2.7"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-arm64.tar.gz"
      sha256 "57dced956ad37a5af807f63b9da81757b029025480b2b27c58966317f315a583"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-amd64.tar.gz"
      sha256 "9b2501fb4921ab7855a66e67f490e3ae543f54531bf67c370b79ba20e8c981c8"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-arm64.tar.gz"
      sha256 "9ce953a7ff52ab4e673fad2dce74903b7e43e73bbcd181d5b6e732c185a4e1c8"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-amd64.tar.gz"
      sha256 "6b1b301580a4a3c9818420260bbedd04ef27c80528fb3c3ff190fe9a6b4d7f5a"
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
