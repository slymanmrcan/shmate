class Shmate < Formula
  desc "Terminal panels for files, ports and system stats in an SSH session"
  homepage "https://slymanmrcan.github.io/shmate/"
  version "1.2.5"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-arm64.tar.gz"
      sha256 "43103d02174f2903913c9bc0189327f3bab148b66b96219647874440c68f6027"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-darwin-amd64.tar.gz"
      sha256 "cd4271fe382f50c83e8c755743b794a36ef93e4b5f95c14e70eec70e8385e08f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-arm64.tar.gz"
      sha256 "afc2b865be288d6959c032bc5df33d8c12751cfd20381ca47345f82f73f34cd7"
    end
    on_intel do
      url "https://github.com/slymanmrcan/shmate/releases/download/v#{version}/shmate-linux-amd64.tar.gz"
      sha256 "600c1b2286779b23983ba4fafac20d3b4e937f9a59c3a98a9721aac0495d157f"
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
