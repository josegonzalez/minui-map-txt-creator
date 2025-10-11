# minui-map-txt-generator

A Go utility that maps ROM files to their descriptions from FinalBurn Neo dat files, creating a tab-delimited mapping file for easy reference.

## Features

- **ROM File Mapping**: Maps ROM files to game descriptions from dat.xml files
- **GitHub Integration**: Download dat files directly from FinalBurn Neo GitHub repository
- **All Dat Files Support**: Process all available dat files simultaneously for comprehensive game coverage
- **Fuzzy Matching**: Find dat files using partial names (e.g., "Arcade" matches "FinalBurn Neo (ClrMame Pro XML, Arcade only).dat")
- **BIOS Support**: Automatically adds period prefix to BIOS games, strips periods from regular games
- **Cross-Platform**: Builds static binaries for Linux (amd64, arm64, arm) and Darwin (amd64, arm64)
- **Caching**: Downloads and caches dat files locally to avoid re-downloading

## Installation

### Pre-built Binaries

Download the appropriate binary for your platform from the [releases](../../releases) page:

- **Linux**: `minui-map-txt-creator-amd64`, `minui-map-txt-creator-arm64`, `vminui-map-txt-creator-arm`
- **macOS**: `minui-map-txt-creator-amd64`, `mminui-ap-txt-creator-arm64`

### Build from Source

```bash
# Clone the repository
git clone https://github.com/minui/minui-map-txt-creator.git
cd minui-map-txt-creator

# Build all platforms and architectures
make build

# Or build specific platform/architecture
make build-specific PLATFORM=linux ARCH=amd64
```

## Usage

### Basic Usage

```bash
# Map ROMs using local dat.xml files
./minui-map-txt-creator -roms roms/ -dat dat.xml -map output.txt

# Map ROMs using multiple local dat.xml files
./minui-map-txt-creator -roms roms/ -dat dat1.xml -dat dat2.xml -map output.txt

# List available dat files from GitHub
./minui-map-txt-creator -list

# Download and use specific dat file
./minui-map-txt-creator -dat-name "Arcade" -roms roms/

# Download and use multiple specific dat files
./minui-map-txt-creator -dat-name "Arcade" -dat-name "NES" -roms roms/

# Process all available dat files for comprehensive coverage
./minui-map-txt-creator -all-dats -roms roms/
```

### Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-roms` | Directory containing ROM files | `roms` |
| `-dat` | Path to local dat.xml file (can be specified multiple times) | `""` |
| `-map` | Path to output map.txt file | `map.txt` |
| `-list` | List available dat files from GitHub | `false` |
| `-dat-name` | Download and use specific dat file by name (can be specified multiple times) | `""` |
| `-all-dats` | Download and process all available dat files | `false` |
| `-ref` | Git reference (branch/tag) for GitHub API | `v1.0.0.02` |
| `-ignore-tls` | Ignore TLS certificate errors | `false` |
| `-cache-dir` | Directory for caching downloaded dat files | System temp dir |
| `-friendly` | Show user-friendly names when listing dat files | `false` |
| `-version` | Show version information | `false` |

### Examples

#### List Available Dat Files

```bash
# List with full names
./minui-map-txt-creator -list

# List with friendly names
./minui-map-txt-creator -list -friendly
```

#### Download and Use Dat Files

```bash
# Use Arcade dat file
./minui-map-txt-creator -dat-name "Arcade" -roms roms/

# Use NES dat file with custom cache directory
./minui-map-txt-creator -dat-name "NES" -roms roms/ -cache-dir ./cache

# Use specific version from GitHub
./minui-map-txt-creator -dat-name "Arcade" -ref master -roms roms/

# Show version information
./minui-map-txt-creator -version
```

#### Fuzzy Matching

```bash
# These all work with fuzzy matching
./minui-map-txt-creator -dat-name "Arcade"     # Matches "Arcade only"
./minui-map-txt-creator -dat-name "NES"        # Matches "NES Games only"
./minui-map-txt-creator -dat-name "Megadrive"  # Matches "Megadrive only"
```

#### Multiple Local Dat Files

```bash
# Process multiple local dat files in order
./minui-map-txt-creator -dat dat1.xml -dat dat2.xml -roms roms/

# Mix different local dat files
./minui-map-txt-creator -dat arcade.xml -dat nes.xml -dat megadrive.xml -roms roms/

# Error handling for missing files
./minui-map-txt-creator -dat missing.xml -roms roms/  # Will exit with error
```

#### Multiple Remote Dat Files

```bash
# Process multiple specific dat files in order
./minui-map-txt-creator -dat-name "Arcade" -dat-name "NES" -roms roms/

# Mix different systems
./minui-map-txt-creator -dat-name "Arcade" -dat-name "Megadrive" -dat-name "PC-Engine" -roms roms/

# Use fuzzy matching with multiple files
./minui-map-txt-creator -dat-name "Games" -dat-name "Arcade" -roms roms/
```

#### Process All Dat Files

```bash
# Process all available dat files for maximum game coverage
./minui-map-txt-creator -all-dats -roms roms/

# Process all dat files with custom cache directory
./minui-map-txt-creator -all-dats -roms roms/ -cache-dir ./cache

# Process all dat files from a specific GitHub reference
./minui-map-txt-creator -all-dats -ref master -roms roms/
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

### Multiple Dat Files Processing

When using multiple `-dat` or `-dat-name` flags, the tool:

1. **Processes files in specified order** - dat files are merged in the order they appear on the command line
2. **Handles duplicates intelligently** - when the same game appears in multiple dat files, the first occurrence is kept
3. **Shows warnings for conflicts** - if duplicate games have different descriptions, a warning is displayed
4. **Error handling differs by source**:
   - **Local files (`-dat`)**: Missing files cause immediate error and exit
   - **Remote files (`-dat-name`)**: Missing files show warnings and processing continues
5. **Provides flexible coverage** - allows you to combine specific systems you're interested in

### All Dat Files Processing

When using the `-all-dats` flag, the tool:

1. **Downloads all available dat files** from the FinalBurn Neo GitHub repository
2. **Processes files alphabetically** to ensure consistent ordering
3. **Merges game data** from multiple dat files, handling duplicates by keeping the first occurrence
4. **Provides comprehensive coverage** of all supported game systems and platforms
5. **Caches downloaded files** to avoid re-downloading on subsequent runs

This approach ensures maximum game coverage while maintaining data consistency and avoiding conflicts between different dat files.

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
