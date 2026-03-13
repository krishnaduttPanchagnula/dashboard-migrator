class Dm < Formula
  desc "Powerful, interactive CLI tool to migrate AWS CloudWatch dashboards to Grafana"
  homepage "https://github.com/krishnaduttPanchagnula/dashboard-migrator"
  url "https://github.com/krishnaduttPanchagnula/dashboard-migrator.git",
      tag:      "v0.2",
      revision: "c2d99f5083388bdd81af35e659e1f22effa3ad56"
  version "0.2"
  head "https://github.com/krishnaduttPanchagnula/dashboard-migrator.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(output: bin/"dm"), "."
  end

  test do
    system "#{bin}/dm", "--help"
  end
end
