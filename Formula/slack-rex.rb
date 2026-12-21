class SlackRex < Formula
  desc "Fast, multi-workspace Slack terminal client and AI-agent bridge"
  homepage "https://github.com/kvkenyon/slack-rex"
  version "0.6.1"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.1/slack-rex_v0.6.1_darwin_arm64.tar.gz"
      sha256 "e2bac15694f8f6fae93a4a232006ca409077dd2729747551de1f18fb3766004c"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.1/slack-rex_v0.6.1_darwin_amd64.tar.gz"
      sha256 "7656fe770b96529464af6cf8c60203bd2b96e4f5a19d3e8474ced71fdecf572d"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.1/slack-rex_v0.6.1_linux_arm64.tar.gz"
      sha256 "0c1caa6c51efcfddbce5fe985cfc0e766db836c5fc24c6050ced01f959233d61"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.6.1/slack-rex_v0.6.1_linux_amd64.tar.gz"
      sha256 "158cb14cc37f2a8ccb162f540c7855f0561458b27ab81dc582d7e56021d014a6"
    end
  end

  def install
    bin.install "slack-rex"
  end

  service do
    run [opt_bin/"slack-rex", "daemon", "--auto-update"]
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
