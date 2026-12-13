class MuseAi < Formula
  desc "Inspect and operate macOS app windows from the terminal"
  homepage "https://github.com/clonn/muse-ai-cli"
  url "https://github.com/clonn/muse-ai-cli/releases/download/v0.1.0/muse-ai-macos-arm64.tar.gz"
  version "0.1.0"
  sha256 "fbc0f95676e67af1dc179eeb771c3827f7d2202e1a7ec1817acd16e62d9a6587"

  depends_on arch: :arm64
  depends_on macos: :sequoia

  def install
    bin.install "muse-ai"
  end

  test do
    assert_equal "muse-ai #{version}", shell_output("#{bin}/muse-ai --version").strip
    assert_match "screen_recording", shell_output("#{bin}/muse-ai doctor")
  end
end
