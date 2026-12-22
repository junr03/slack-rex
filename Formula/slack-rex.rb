class SlackRex < Formula
  desc "Fast, multi-workspace Slack terminal client and AI-agent bridge"
  homepage "https://github.com/kvkenyon/slack-rex"
  version "0.6.2"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.2/slack-rex_v0.6.2_darwin_arm64.tar.gz"
      sha256 "827a420ce74f3adf7d7533520c1df58b60472812666075ed2651d72c6c418c46"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.2/slack-rex_v0.6.2_darwin_amd64.tar.gz"
      sha256 "ebe2cde268319834b70dd3c11885317c77032abd72ffe5c6ece53c15882a1e95"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.2/slack-rex_v0.6.2_linux_arm64.tar.gz"
      sha256 "f74e98b0ca61431c27b7e1e443351ba632d92e8aa86dfd760cda771405016443"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.2/slack-rex_v0.6.2_linux_amd64.tar.gz"
      sha256 "ea874c8885b59669530f6cb2ec8e96c005adb1b04254d14b07e9b10d5f9a9b72"
    end
  end

  def install
    bin.install "slack-rex"
  end

  service do
    run [opt_bin/"slack-rex", "daemon"]
    keep_alive true
    log_path var/"log/slack-rex.log"
    error_log_path var/"log/slack-rex.log"
  end

  def caveats
    <<~EOS
      To authenticate a Slack workspace:
        slack-rex auth

      To run the background daemon via Homebrew services (or `slack-rex service install`):
        brew services start slack-rex

      Then launch the TUI in any terminal:
        slack-rex
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/slack-rex version")
  end
end
