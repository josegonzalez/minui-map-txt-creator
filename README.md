# Map Text Generator

A Go utility that maps ROM files to their descriptions from FinalBurn Neo dat files, creating a tab-delimited mapping file for easy reference.

## Features

- **ROM File Mapping**: Maps ROM files to game descriptions from dat.xml files
- **GitHub Integration**: Download dat files directly from FinalBurn Neo GitHub repository
- **Fuzzy Matching**: Find dat files using partial names (e.g., "Arcade" matches "FinalBurn Neo (ClrMame Pro XML, Arcade only).dat")
- **BIOS Support**: Automatically adds period prefix to BIOS games, strips periods from regular games
- **Cross-Platform**: Builds static binaries for Linux (amd64, arm64, arm) and Darwin (amd64, arm64)
- **Caching**: Downloads and caches dat files locally to avoid re-downloading

## Installation

### Pre-built Binaries

Download the appropriate binary for your platform from the [releases](../../releases) page:

- **Linux**: `map-txt-generator-amd64`, `map-txt-generator-arm64`, `map-txt-generator-arm`
- **macOS**: `map-txt-generator-amd64`, `map-txt-generator-arm64`

### Build from Source

```bash
# Clone the repository
git clone https://github.com/minui/minui-map-text-creator.git
cd minui-map-text-creator

# Build all platforms and architectures
make build

# Or build specific platform/architecture
make build-specific PLATFORM=linux ARCH=amd64
```

## Usage

### Basic Usage

```bash
# Map ROMs using local dat.xml file
./map-txt-generator -roms roms/ -dat dat.xml -map output.txt

# List available dat files from GitHub
./map-txt-generator -list

# Download and use specific dat file
./map-txt-generator -dat-name "Arcade" -roms roms/
```

### Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-roms` | Directory containing ROM files | `roms` |
| `-dat` | Path to local dat.xml file | `dat.xml` |
| `-map` | Path to output map.txt file | `map.txt` |
| `-list` | List available dat files from GitHub | `false` |
| `-dat-name` | Download and use specific dat file by name | `""` |
| `-ref` | Git reference (branch/tag) for GitHub API | `v1.0.0.02` |
| `-ignore-tls` | Ignore TLS certificate errors | `false` |
| `-cache-dir` | Directory for caching downloaded dat files | System temp dir |
| `-friendly` | Show user-friendly names when listing dat files | `false` |
| `-version` | Show version information | `false` |

### Examples

#### List Available Dat Files

```bash
# List with full names
./map-txt-generator -list

# List with friendly names
./map-txt-generator -list -friendly
```

#### Download and Use Dat Files

```bash
# Use Arcade dat file
./map-txt-generator -dat-name "Arcade" -roms roms/

# Use NES dat file with custom cache directory
./map-txt-generator -dat-name "NES" -roms roms/ -cache-dir ./cache

# Use specific version from GitHub
./map-txt-generator -dat-name "Arcade" -ref master -roms roms/

# Show version information
./map-txt-generator -version
```

#### Fuzzy Matching

```bash
# These all work with fuzzy matching
./map-txt-generator -dat-name "Arcade"     # Matches "Arcade only"
./map-txt-generator -dat-name "NES"        # Matches "NES Games only"
./map-txt-generator -dat-name "Megadrive"  # Matches "Megadrive only"
```

## Output Format

The generated map.txt file contains tab-delimited entries:

```bash
filename.zip Game Description
biosfile.zip .BIOS Description
```

- **Regular games**: Description as-is from dat file
- **BIOS games**: Description prefixed with a period (`.`)
- **Tab-delimited**: Filename and description separated by tab character

## Development

### Prerequisites

- Go 1.16 or later
- Make (for building)

### Building

```bash
# Build all platforms
make build

# Build specific platform
make build-darwin
make build-linux

# Build specific platform/architecture
make build-specific PLATFORM=linux ARCH=amd64
```

### Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Format code
make fmt

# Run linter
make lint
```

### Available Make Targets

| Target | Description |
|--------|-------------|
| `build` | Build all platforms and architectures |
| `build-darwin` | Build Darwin (macOS) binaries |
| `build-linux` | Build Linux binaries |
| `build-specific` | Build specific platform/architecture |
| `test` | Run tests |
| `test-coverage` | Run tests with coverage |
| `fmt` | Format code |
| `lint` | Run linter |
| `clean` | Remove build artifacts |
| `help` | Show help |

## Supported Platforms

| Platform | Architectures | Binary Type |
|----------|---------------|-------------|
| Linux | amd64, arm64, arm | Static |
| macOS | amd64, arm64 | Minimal dependencies |

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [FinalBurn Neo](https://github.com/libretro/FBNeo) for providing the dat files
- Go community for excellent tooling and libraries
