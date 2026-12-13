class MuseAi < Formula
  desc "Inspect and operate macOS app windows from the terminal"
  homepage "https://github.com/clonn/muse-ai-cli"
  url "https://github.com/clonn/muse-ai-cli/releases/download/v0.2.0/muse-ai-macos-arm64.tar.gz"
  version "0.2.0"
  sha256 "27f62ed0d76fbb85d0dfcdd8964bc151b26b86feff703d0e94618c8a626b1bbf"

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
