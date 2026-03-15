# 🚀 dnsreset

A lightweight CLI tool to fix macOS DNS connectivity issues by flushing the DNS cache and restarting the mDNSResponder service.

## The Problem

macOS sometimes gets stuck in a state where DNS resolution fails, preventing you from connecting to websites. A simple network restart doesn't always fix it. The browser shows "Can't reach this website" while the internet connection appears to be working fine.

This is a known macOS issue where the DNS cache becomes corrupted or mDNSResponder (the system daemon that handles DNS queries) stops responding correctly. The solution is to flush the DNS cache and restart the responsible service.

## The Solution

`dnsreset` automates the fix with a single command:

```bash
sudo dnsreset
```

It performs two essential operations:
1. **Flushes the DNS cache** - Clears any corrupted or stale DNS records
2. **Restarts mDNSResponder** - Force-restarts the macOS DNS service

Your internet connection should be restored immediately.

## ✨ Features

- ⚡ **Lightning fast** - Performs DNS reset in milliseconds
- 🎨 **Colored output** - Easy-to-read status messages
- 🔒 **Lightweight** - Single binary with minimal dependencies

- 🔧 **Simple** - No configuration needed

## 📋 Requirements

- **macOS** (10.x or later)
- **sudo privileges** - Required to restart the mDNSResponder service
- Go 1.25.0+ (only needed if building from source)

## 🛠️ Installation

### Option 1: Using Homebrew (Coming Soon)

```bash
brew install dougpark/tap/dnsreset
```

### Option 2: Download Pre-built Binary

1. Visit the [Releases](https://github.com/dougpark/go-dnsreset/releases) page
2. Download the latest `dnsreset` binary for your platform
3. Make it executable:
   ```bash
   chmod +x dnsreset
   ```
4. Move it to your PATH (e.g., `/usr/local/bin/`):
   ```bash
   sudo mv dnsreset /usr/local/bin/
   ```

### Option 3: Build from Source

```bash
git clone https://github.com/dougpark/go-dnsreset.git
cd go-dnsreset
./build.sh
```

The binary will be in the `dist/` directory. You can then move it to your PATH:

```bash
sudo cp dist/dnsreset /usr/local/bin/
```

To build and install directly:

```bash
./build.sh -p  # Installs to ~/bin/ with version metadata
```

## 🚀 Usage

### Basic Usage

```bash
sudo dnsreset
```

### What It Does

When you run `dnsreset`, it will:

1. Display the tool version and build information
2. Verify you have sudo privileges
3. Flush the DNS cache using `dscacheutil -flushcache`
4. Restart mDNSResponder with `killall -HUP mDNSResponder`
5. Confirm successful completion

### Example Output

```
Running dnsreset script (Go version)...
dnsreset version: a3f7b2c (2026-03-15 10:30:45)
Flushing DNS cache and restarting mDNSResponder...
DNS cache flushed and mDNSResponder restarted.
```

## 🔍 Troubleshooting

### "This script requires sudo privileges"

You must run the command with `sudo`:

```bash
sudo dnsreset
```

### Still not working?

If your DNS issues persist after running `dnsreset`, try these additional steps:

1. **Restart your network interface:**
   ```bash
   sudo ifconfig en0 down
   sudo ifconfig en0 up
   ```

2. **Manually restart the DNS service:**
   ```bash
   sudo launchctl stop com.apple.mDNSResponder
   sudo launchctl start com.apple.mDNSResponder
   ```

3. **Check your network settings:**
   - System Settings → Network → Wi-Fi (or Ethernet) → DNS Servers
   - Try using Google DNS (8.8.8.8) or Cloudflare (1.1.1.1)

4. **Restart your Mac** - Sometimes a full reboot resolves deeper DNS issues

## 📦 Building

- **macOS (ARM64/Apple Silicon)** - Default build

All builds include automatic version and build date metadata.

## 🤝 Contributing

Contributions are welcome! Feel free to:

- Open an issue for bugs or feature requests
- Submit a pull request with improvements
- Suggest enhancements to the documentation

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔗 Resources

- [Apple DNS Resolution](https://support.apple.com/en-us/HT202894)
- [macOS mDNSResponder](https://discussions.apple.com/thread/250435567)
- [Understanding DNS on macOS](https://developer.apple.com/library/archive/qa/qa1357/_index.html)

## 💡 Why Go?

This tool was written in Go to provide:
- Fast, single-binary distribution (no runtime dependencies)
- Easy cross-compilation for multiple platforms
- Simple, readable source code
- Minimal memory footprint

---

**Made with ❤️ for macOS users frustrated with DNS issues**
