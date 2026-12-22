# Update only the four pinned release archives, matching them by filename.
tag, manifest = ARGV
abort "Expected a stable release tag" unless tag&.match?(/\Av\d+\.\d+\.\d+\z/)

path = "Formula/shmate.rb"
formula = File.read(path)
abort "Missing formula version" unless formula.sub!(/^  version "[^"]+"$/, %(  version "#{tag.delete_prefix("v")}"))

lines = File.readlines(manifest, chomp: true)
%w[linux darwin].product(%w[amd64 arm64]).each do |os, arch|
  archive = "shmate-#{os}-#{arch}.tar.gz"
  hashes = lines.filter_map { |line| line[/\A([a-f0-9]{64})\s+#{Regexp.escape(archive)}\z/, 1] }
  abort "Expected one checksum for #{archive}" unless hashes.size == 1

  pattern = %r{(/#{Regexp.escape(archive)}"\n +sha256 ")[a-f0-9]{64}"}
  abort "Missing #{archive} in formula" unless formula.sub!(pattern) { %(#{$1}#{hashes.first}") }
end
File.write(path, formula)
