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

type DataFile struct {
	Games []Game `xml:"game"`
}

type Game struct {
	Name        string `xml:"name,attr"`
	IsBios      string `xml:"isbios,attr"`
	Description string `xml:"description"`
}

type GitHubFile struct {
	Name        string `json:"name"`
	DownloadURL string `json:"download_url"`
}

func createHTTPClient(ignoreTLS bool) *http.Client {
	if ignoreTLS {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		return &http.Client{Transport: tr}
	}
	return &http.Client{}
}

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

func getUserFriendlyName(filename string) string {
	// Remove "FinalBurn Neo (ClrMame Pro XML, " prefix and ").dat" suffix
	prefix := "FinalBurn Neo (ClrMame Pro XML, "
	suffix := ").dat"

	if strings.HasPrefix(filename, prefix) && strings.HasSuffix(filename, suffix) {
		content := filename[len(prefix) : len(filename)-len(suffix)]
		// Remove " only" suffix if present
		content = strings.TrimSuffix(content, " only")
		return content
	}
	return filename
}

func processGameDescription(description, isBios string) string {
	if isBios == "yes" {
		return "." + description
	}
	// Strip any leading periods from non-BIOS games
	return strings.TrimLeft(description, ".")
}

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

// mergeDataFiles combines multiple DataFile structures into one
// Games are processed in alphabetical order by dat file name
func mergeDataFiles(dataFiles []DataFile) DataFile {
	var merged DataFile
	gameMap := make(map[string]Game)

	for _, dataFile := range dataFiles {
		for _, game := range dataFile.Games {
			existingGame, exists := gameMap[game.Name]
			if exists && existingGame.Description != game.Description {
				fmt.Printf("Warning: Duplicate game name found: %s description mismatch: %s != %s\n", game.Name, existingGame.Description, game.Description)
			} else {
				gameMap[game.Name] = game
			}
		}
	}

	// Convert map back to slice
	for _, game := range gameMap {
		merged.Games = append(merged.Games, game)
	}

	return merged
}

// processAllDatFiles downloads and processes all available dat files
func processAllDatFiles(ref string, ignoreTLS bool, cacheDir string) (DataFile, error) {
	files, err := listDatFiles(ref, ignoreTLS)
	if err != nil {
		return DataFile{}, err
	}

	// Sort files alphabetically by name
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name < files[j].Name
	})

	var allDataFiles []DataFile

	for _, file := range files {
		cacheFile := filepath.Join(cacheDir, file.Name)

		// Download if not cached
		if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", file.Name)
			err = downloadAndCacheDat(file.DownloadURL, cacheFile, ignoreTLS)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Error downloading %s: %v\n", file.Name, err)
				continue
			}
		}

		// Read and parse the dat file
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

// getDataFile retrieves and parses dat content based on command line flags
func getDataFile(datFile, datName string, allDats bool, ref string, ignoreTLS bool, cacheDir string) (DataFile, error) {
	if allDats {
		// Process all available dat files
		err := os.MkdirAll(cacheDir, 0755)
		if err != nil {
			return DataFile{}, fmt.Errorf("error creating cache directory: %v", err)
		}

		return processAllDatFiles(ref, ignoreTLS, cacheDir)
	}

	var datContent []byte
	var err error

	if datName != "" {
		// Download specific dat file
		files, err := listDatFiles(ref, ignoreTLS)
		if err != nil {
			return DataFile{}, fmt.Errorf("error fetching dat list: %v", err)
		}

		var selectedFile *GitHubFile

		// First try exact match
		for _, file := range files {
			if file.Name == datName {
				selectedFile = &file
				break
			}
		}

		// If no exact match, try fuzzy matching
		if selectedFile == nil {
			matches := findMatchingDatFiles(files, datName)

			if len(matches) == 0 {
				return DataFile{}, fmt.Errorf("no dat files found matching '%s'", datName)
			} else if len(matches) == 1 {
				selectedFile = &matches[0]
			} else {
				var matchNames []string
				for _, match := range matches {
					matchNames = append(matchNames, match.Name)
				}
				return DataFile{}, fmt.Errorf("multiple dat files found matching '%s': %v", datName, matchNames)
			}
		}

		cacheFile := filepath.Join(cacheDir, selectedFile.Name)
		err = os.MkdirAll(cacheDir, 0755)
		if err != nil {
			return DataFile{}, fmt.Errorf("error creating cache directory: %v", err)
		}

		if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", selectedFile.Name)
			err = downloadAndCacheDat(selectedFile.DownloadURL, cacheFile, ignoreTLS)
			if err != nil {
				return DataFile{}, fmt.Errorf("error downloading dat file: %v", err)
			}
		}

		datContent, err = os.ReadFile(cacheFile)
		if err != nil {
			return DataFile{}, fmt.Errorf("error reading cached dat file: %v", err)
		}
	} else {
		// Read local dat file
		datContent, err = os.ReadFile(datFile)
		if err != nil {
			return DataFile{}, fmt.Errorf("error reading dat file: %v", err)
		}
	}

	// Parse the dat content
	var dataFile DataFile
	err = xml.Unmarshal(datContent, &dataFile)
	if err != nil {
		return DataFile{}, fmt.Errorf("error parsing dat file: %v", err)
	}

	return dataFile, nil
}

func main() {
	romsDir := flag.String("roms", "roms", "Directory containing ROM files")
	datFile := flag.String("dat", "dat.xml", "Path to dat.xml file")
	mapFile := flag.String("map", "map.txt", "Path to output map.txt file")
	listDats := flag.Bool("list", false, "List available dat files from GitHub")
	datName := flag.String("dat-name", "", "Download and use specific dat file by name")
	allDats := flag.Bool("all-dats", false, "Download and process all available dat files")
	ref := flag.String("ref", "v1.0.0.02", "Git reference (branch/tag) for GitHub API")
	ignoreTLS := flag.Bool("ignore-tls", false, "Ignore TLS certificate errors")
	cacheDir := flag.String("cache-dir", os.TempDir(), "Directory for caching downloaded dat files")
	friendly := flag.Bool("friendly", false, "Show user-friendly names when listing dat files")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	if *showVersion {
		fmt.Printf("minui-map-txt-creator version %s\n", version)
		return
	}

	if *listDats {
		files, err := listDatFiles(*ref, *ignoreTLS)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing dat files: %v\n", err)
			os.Exit(1)
		}
		for _, file := range files {
			if *friendly {
				fmt.Printf("%s\n", getUserFriendlyName(file.Name))
			} else {
				fmt.Printf("%s\n", file.Name)
			}
		}
		return
	}

	// Get the data file based on command line flags
	dataFile, err := getDataFile(*datFile, *datName, *allDats, *ref, *ignoreTLS, *cacheDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting dat file: %v\n", err)
		os.Exit(1)
	}

	files, err := os.ReadDir(*romsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading roms directory: %v\n", err)
		os.Exit(1)
	}

	mapContent := getMapTxtContents(dataFile, files)

	err = os.WriteFile(*mapFile, []byte(mapContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing map file: %v\n", err)
		os.Exit(1)
	}
}
