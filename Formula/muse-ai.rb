class MuseAi < Formula
  desc "Inspect and operate macOS app windows from the terminal"
  homepage "https://github.com/clonn/muse-ai-cli"
  url "https://github.com/clonn/muse-ai-cli/releases/download/v0.4.0/muse-ai-macos-arm64.tar.gz"
  version "0.4.0"
  sha256 "dcf45cb5d466f85bd19c5c97123057757d8902c41b1a86caa6bc0406032d2f3c"

  depends_on arch: :arm64
  depends_on macos: :sequoia

  def install
    libexec.install "muse-ai", "muse-ai-native-#{version}"
    bin.install_symlink libexec/"muse-ai"
  end

  test do
    assert_equal "muse-ai #{version}", shell_output("#{bin}/muse-ai --version").strip
    assert_match "screen_recording", shell_output("#{bin}/muse-ai doctor")
  end
end
