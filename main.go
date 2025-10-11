package main

import (
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	version = "dev"
)

// Config holds all the parsed command line flags
type Config struct {
	// RomsDir is the directory containing ROM files
	RomsDir string
	// DatFiles contains the paths to local dat.xml files
	DatFiles []string
	// MapFile is the path to the output map.txt file
	MapFile string
	// ListDats indicates whether to list available dat files from GitHub
	ListDats bool
	// DatNames contains the names of specific dat files to download
	DatNames []string
	// AllDats indicates whether to process all available dat files
	AllDats bool
	// Ref is the git reference (branch/tag) for GitHub API
	Ref string
	// IgnoreTLS indicates whether to ignore TLS certificate errors
	IgnoreTLS bool
	// CacheDir is the directory for caching downloaded dat files
	CacheDir string
	// Friendly indicates whether to show user-friendly names when listing dat files
	Friendly bool
	// ShowVersion indicates whether to show version information
	ShowVersion bool
}

// DataFile represents the root structure of a dat file containing game information
type DataFile struct {
	// Games is the list of games contained in the dat file
	Games []Game `xml:"game"`
}

// Game represents a single game entry in a dat file
type Game struct {
	// Name is the unique identifier for the game
	Name string `xml:"name,attr"`
	// IsBios indicates whether this game is a BIOS file
	IsBios string `xml:"isbios,attr"`
	// Description is the human-readable name of the game
	Description string `xml:"description"`
}

// GitHubFile represents a file entry from the GitHub API
type GitHubFile struct {
	// Name is the filename
	Name string `json:"name"`
	// DownloadURL is the URL to download the file
	DownloadURL string `json:"download_url"`
}

// createHTTPClient creates an HTTP client with optional TLS verification disabled
func createHTTPClient(ignoreTLS bool) *http.Client {
	if ignoreTLS {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		return &http.Client{Transport: tr}
	}
	return &http.Client{}
}

// downloadAndCacheDat downloads a dat file from the given URL and saves it to the specified filename
func downloadAndCacheDat(url, filename string, ignoreTLS bool) error {
	client := createHTTPClient(ignoreTLS)
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download: %s", resp.Status)
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}

// listDatFiles fetches the list of available dat files from the FinalBurn Neo GitHub repository
func listDatFiles(ref string, ignoreTLS bool) ([]GitHubFile, error) {
	url := fmt.Sprintf("https://api.github.com/repos/libretro/FBNeo/contents/dats?ref=%s", ref)
	client := createHTTPClient(ignoreTLS)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch dat list: %s", resp.Status)
	}

	var files []GitHubFile
	err = json.NewDecoder(resp.Body).Decode(&files)
	return files, err
}

// findMatchingDatFiles finds dat files that match the given query string using case-insensitive substring matching
func findMatchingDatFiles(files []GitHubFile, query string) []GitHubFile {
	var matches []GitHubFile
	queryLower := strings.ToLower(query)

	for _, file := range files {
		fileNameLower := strings.ToLower(file.Name)
		if strings.Contains(fileNameLower, queryLower) {
			matches = append(matches, file)
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Name < matches[j].Name
	})

	return matches
}

// getUserFriendlyName extracts a user-friendly name from a FinalBurn Neo dat filename
func getUserFriendlyName(filename string) string {
	prefix := "FinalBurn Neo (ClrMame Pro XML, "
	suffix := ").dat"

	if strings.HasPrefix(filename, prefix) && strings.HasSuffix(filename, suffix) {
		content := filename[len(prefix) : len(filename)-len(suffix)]
		content = strings.TrimSuffix(content, " only")
		return content
	}
	return filename
}

// processGameDescription processes a game description based on whether it's a BIOS file
func processGameDescription(description, isBios string) string {
	if isBios == "yes" {
		return "." + description
	}
	return strings.TrimLeft(description, ".")
}

// getMapTxtContents generates the content for a map.txt file by matching ROM files to game descriptions
func getMapTxtContents(dataFile DataFile, files []os.DirEntry) string {
	gameMap := make(map[string]string)
	for _, game := range dataFile.Games {
		description := processGameDescription(game.Description, game.IsBios)
		gameMap[game.Name] = description
	}

	var result strings.Builder
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filename := file.Name()
		if strings.HasPrefix(filename, ".") || filename == "map.txt" {
			continue
		}

		gameName := strings.TrimSuffix(filename, ".zip")

		if description, exists := gameMap[gameName]; exists {
			result.WriteString(fmt.Sprintf("%s\t%s\n", filename, description))
		}
	}

	return result.String()
}

// mergeDataFiles combines multiple DataFile structures into one, handling duplicates by keeping the first occurrence
func mergeDataFiles(dataFiles []DataFile) DataFile {
	var merged DataFile
	gameMap := make(map[string]Game)

	for _, dataFile := range dataFiles {
		for _, game := range dataFile.Games {
			existingGame, exists := gameMap[game.Name]
			if exists && existingGame.Description != game.Description {
				fmt.Fprintf(os.Stderr, "Warning: Duplicate game name found: %s description mismatch: %s != %s\n", game.Name, existingGame.Description, game.Description)
			} else {
				gameMap[game.Name] = game
			}
		}
	}

	for _, game := range gameMap {
		merged.Games = append(merged.Games, game)
	}

	return merged
}

// processAllDatFiles downloads and processes all available dat files from the FinalBurn Neo repository
func processAllDatFiles(ref string, ignoreTLS bool, cacheDir string) (DataFile, error) {
	files, err := listDatFiles(ref, ignoreTLS)
	if err != nil {
		return DataFile{}, err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name < files[j].Name
	})

	var allDataFiles []DataFile

	for _, file := range files {
		cacheFile := filepath.Join(cacheDir, file.Name)

		if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", file.Name)
			err = downloadAndCacheDat(file.DownloadURL, cacheFile, ignoreTLS)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Error downloading %s: %v\n", file.Name, err)
				continue
			}
		}

		datContent, err := os.ReadFile(cacheFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Error reading %s: %v\n", file.Name, err)
			continue
		}

		var dataFile DataFile
		err = xml.Unmarshal(datContent, &dataFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Error parsing %s: %v\n", file.Name, err)
			continue
		}

		allDataFiles = append(allDataFiles, dataFile)
		fmt.Printf("Processed %s (%d games)\n", file.Name, len(dataFile.Games))
	}

	if len(allDataFiles) == 0 {
		return DataFile{}, fmt.Errorf("no dat files could be processed")
	}

	merged := mergeDataFiles(allDataFiles)
	fmt.Printf("Merged %d dat files into %d unique games\n", len(allDataFiles), len(merged.Games))

	return merged, nil
}

// processMultipleDatFiles downloads and processes multiple specific dat files based on the provided names
func processMultipleDatFiles(datNames []string, ref string, ignoreTLS bool, cacheDir string) (DataFile, error) {
	files, err := listDatFiles(ref, ignoreTLS)
	if err != nil {
		return DataFile{}, fmt.Errorf("error fetching dat list: %v", err)
	}

	err = os.MkdirAll(cacheDir, 0755)
	if err != nil {
		return DataFile{}, fmt.Errorf("error creating cache directory: %v", err)
	}

	var allDataFiles []DataFile
	var processedCount int

	for _, datName := range datNames {
		var selectedFile *GitHubFile

		for _, file := range files {
			if file.Name == datName {
				selectedFile = &file
				break
			}
		}

		if selectedFile == nil {
			matches := findMatchingDatFiles(files, datName)

			if len(matches) == 0 {
				fmt.Fprintf(os.Stderr, "Warning: No dat files found matching '%s', skipping\n", datName)
				continue
			} else if len(matches) == 1 {
				selectedFile = &matches[0]
			} else {
				fmt.Fprintf(os.Stderr, "Warning: Multiple dat files found matching '%s':\n", datName)
				for _, match := range matches {
					fmt.Fprintf(os.Stderr, "  %s\n", match.Name)
				}
				fmt.Fprintf(os.Stderr, "Using first match: %s\n", matches[0].Name)
				selectedFile = &matches[0]
			}
		}

		cacheFile := filepath.Join(cacheDir, selectedFile.Name)

		if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", selectedFile.Name)
			err = downloadAndCacheDat(selectedFile.DownloadURL, cacheFile, ignoreTLS)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Error downloading %s: %v, skipping\n", selectedFile.Name, err)
				continue
			}
		}

		datContent, err := os.ReadFile(cacheFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Error reading %s: %v, skipping\n", selectedFile.Name, err)
			continue
		}

		var dataFile DataFile
		err = xml.Unmarshal(datContent, &dataFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Error parsing %s: %v, skipping\n", selectedFile.Name, err)
			continue
		}

		allDataFiles = append(allDataFiles, dataFile)
		processedCount++
		fmt.Printf("Processed %s (%d games)\n", selectedFile.Name, len(dataFile.Games))
	}

	if processedCount == 0 {
		return DataFile{}, fmt.Errorf("no dat files could be processed from the specified names")
	}

	merged := mergeDataFiles(allDataFiles)
	fmt.Printf("Merged %d dat files into %d unique games\n", len(allDataFiles), len(merged.Games))

	return merged, nil
}

// processMultipleLocalDatFiles reads and processes multiple local dat files
func processMultipleLocalDatFiles(datFiles []string) (DataFile, error) {
	var allDataFiles []DataFile
	var processedCount int

	for _, datFile := range datFiles {
		datContent, err := os.ReadFile(datFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Cannot read dat file '%s': %v\n", datFile, err)
			return DataFile{}, fmt.Errorf("error reading dat file '%s': %v", datFile, err)
		}

		var dataFile DataFile
		err = xml.Unmarshal(datContent, &dataFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Cannot parse dat file '%s': %v\n", datFile, err)
			return DataFile{}, fmt.Errorf("error parsing dat file '%s': %v", datFile, err)
		}

		allDataFiles = append(allDataFiles, dataFile)
		processedCount++
		fmt.Printf("Processed %s (%d games)\n", datFile, len(dataFile.Games))
	}

	if processedCount == 0 {
		return DataFile{}, fmt.Errorf("no dat files could be processed")
	}

	merged := mergeDataFiles(allDataFiles)
	if len(allDataFiles) > 1 {
		fmt.Printf("Merged %d dat files into %d unique games\n", len(allDataFiles), len(merged.Games))
	}

	return merged, nil
}

// getDataFile retrieves and parses dat content based on the provided configuration
func getDataFile(config *Config) (DataFile, error) {
	if config.AllDats {
		err := os.MkdirAll(config.CacheDir, 0755)
		if err != nil {
			return DataFile{}, fmt.Errorf("error creating cache directory: %v", err)
		}

		return processAllDatFiles(config.Ref, config.IgnoreTLS, config.CacheDir)
	}

	if len(config.DatNames) > 0 {
		return processMultipleDatFiles(config.DatNames, config.Ref, config.IgnoreTLS, config.CacheDir)
	}

	if len(config.DatFiles) > 0 {
		return processMultipleLocalDatFiles(config.DatFiles)
	}

	return DataFile{}, fmt.Errorf("no dat files specified")
}

// parseFlags parses command line flags and returns a Config struct
func parseFlags() *Config {
	config := &Config{}

	romsDir := flag.String("roms", "roms", "Directory containing ROM files")
	var datFiles []string
	flag.Func("dat", "Path to local dat.xml file (can be specified multiple times)", func(value string) error {
		datFiles = append(datFiles, value)
		return nil
	})
	mapFile := flag.String("map", "map.txt", "Path to output map.txt file")
	listDats := flag.Bool("list", false, "List available dat files from GitHub")
	var datNames []string
	flag.Func("dat-name", "Download and use specific dat file by name (can be specified multiple times)", func(value string) error {
		datNames = append(datNames, value)
		return nil
	})
	allDats := flag.Bool("all-dats", false, "Download and process all available dat files")
	ref := flag.String("ref", "v1.0.0.02", "Git reference (branch/tag) for GitHub API")
	ignoreTLS := flag.Bool("ignore-tls", false, "Ignore TLS certificate errors")
	cacheDir := flag.String("cache-dir", os.TempDir(), "Directory for caching downloaded dat files")
	friendly := flag.Bool("friendly", false, "Show user-friendly names when listing dat files")
	showVersion := flag.Bool("version", false, "Show version information")

	flag.Parse()

	config.RomsDir = *romsDir
	config.DatFiles = datFiles
	config.MapFile = *mapFile
	config.ListDats = *listDats
	config.DatNames = datNames
	config.AllDats = *allDats
	config.Ref = *ref
	config.IgnoreTLS = *ignoreTLS
	config.CacheDir = *cacheDir
	config.Friendly = *friendly
	config.ShowVersion = *showVersion

	return config
}

// cmdVersion shows the version information
func cmdVersion() error {
	fmt.Printf("minui-map-txt-creator version %s\n", version)
	return nil
}

// cmdList lists available dat files from GitHub
func cmdList(config *Config) error {
	files, err := listDatFiles(config.Ref, config.IgnoreTLS)
	if err != nil {
		return fmt.Errorf("error listing dat files: %v", err)
	}
	for _, file := range files {
		if config.Friendly {
			fmt.Printf("%s\n", getUserFriendlyName(file.Name))
		} else {
			fmt.Printf("%s\n", file.Name)
		}
	}
	return nil
}

// cmdGenerateMapTxt generates the map.txt file
func cmdGenerateMapTxt(config *Config) error {
	dataFile, err := getDataFile(config)
	if err != nil {
		return fmt.Errorf("error getting dat file: %v", err)
	}

	files, err := os.ReadDir(config.RomsDir)
	if err != nil {
		return fmt.Errorf("error reading roms directory: %v", err)
	}

	mapContent := getMapTxtContents(dataFile, files)

	err = os.WriteFile(config.MapFile, []byte(mapContent), 0644)
	if err != nil {
		return fmt.Errorf("error writing map file: %v", err)
	}

	return nil
}

// main is the entry point of the application
func main() {
	config := parseFlags()

	var err error

	if config.ShowVersion {
		err = cmdVersion()
	} else if config.ListDats {
		err = cmdList(config)
	} else {
		err = cmdGenerateMapTxt(config)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
