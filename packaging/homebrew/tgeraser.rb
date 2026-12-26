class Tgeraser < Formula
  desc "无需管理员权限即可删除所有 Telegram 消息的命令行工具"
  homepage "https://github.com/WAOR/go-tgeraser"
  license "MIT"
  version "VERSION_PLACEHOLDER"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/WAOR/go-tgeraser/releases/download/vVERSION_PLACEHOLDER/tgeraser-darwin-arm64"
      sha256 "SHA256_MACOS_ARM64"
    else
      url "https://github.com/WAOR/go-tgeraser/releases/download/vVERSION_PLACEHOLDER/tgeraser-darwin-amd64"
      sha256 "SHA256_MACOS_AMD64"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/WAOR/go-tgeraser/releases/download/vVERSION_PLACEHOLDER/tgeraser-linux-arm64"
      sha256 "SHA256_LINUX_ARM64"
    else
      url "https://github.com/WAOR/go-tgeraser/releases/download/vVERSION_PLACEHOLDER/tgeraser-linux-amd64"
      sha256 "SHA256_LINUX_AMD64"
    end
  end

  def install
    binary = Dir["tgeraser*"].first
    bin.install binary => "tgeraser"
  end

  test do
    assert_match "tgeraser 版本", shell_output("#{bin}/tgeraser --version")
  end
end
