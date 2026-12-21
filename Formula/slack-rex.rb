class SlackRex < Formula
  desc "Fast, multi-workspace Slack terminal client and AI-agent bridge"
  homepage "https://github.com/kvkenyon/slack-rex"
  version "0.5.1"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.5.1/slack-rex_v0.5.1_darwin_arm64.tar.gz"
      sha256 "0abe9e377cbc866038aa602a37bd3e66a45baead9ef9b89d28c196e2a01064ca"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.5.1/slack-rex_v0.5.1_darwin_amd64.tar.gz"
      sha256 "0c772923b62a10f208341c40c61e0f90f0d14077cb489858e048f264c1328562"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.5.1/slack-rex_v0.5.1_linux_arm64.tar.gz"
      sha256 "64fcf2b9142b813fc2dde568e543b8a29cbdd46eb227280b89b6fad3be8c3f71"
    else
      url "https://github.com/kvkenyon/slack-rex/releases/download/v0.5.1/slack-rex_v0.5.1_linux_amd64.tar.gz"
      sha256 "eddfd61c3f5908d8a78565d04f2c4beea4ce2dd0576242ca2789e765d0738fa2"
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
