class Shmate < Formula
  desc "Terminal panels for files, ports and system stats in an SSH session"
  homepage "https://slymanmrcan.github.io/shmate/"
  version "1.0.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-arm64.tar.gz"
      sha256 "43dd751277cf04f208815aa4b1f6be6ee937ff97e92464705e898a505943d02c"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-amd64.tar.gz"
      sha256 "4f60432fdd49823020c63e4848ad77a5bdac0d358279410a0e647da1584965e4"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-arm64.tar.gz"
      sha256 "95dd39f6cabb0ebe2dcbbc8acdb27bd20632f332b98763f20d464d01e96f9a9f"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-amd64.tar.gz"
      sha256 "d227a7f05d550b13099b7b32bf0b3d5e4132337482e98a1b2537def246ffc3f2"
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
