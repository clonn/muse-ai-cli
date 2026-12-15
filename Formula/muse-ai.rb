class MuseAi < Formula
  desc "Inspect and operate macOS app windows from the terminal"
  homepage "https://github.com/clonn/muse-ai-cli"
  url "https://github.com/clonn/muse-ai-cli/releases/download/v0.3.1/muse-ai-macos-arm64.tar.gz"
  version "0.3.1"
  sha256 "0efac8a058c72532390bf5190d9182d76134ff68ff50c1dba4154619c759b263"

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
