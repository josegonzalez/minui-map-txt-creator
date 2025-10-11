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
	version   = "dev"
	buildTime = "unknown"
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

func main() {
	romsDir := flag.String("roms", "roms", "Directory containing ROM files")
	datFile := flag.String("dat", "dat.xml", "Path to dat.xml file")
	mapFile := flag.String("map", "map.txt", "Path to output map.txt file")
	listDats := flag.Bool("list", false, "List available dat files from GitHub")
	datName := flag.String("dat-name", "", "Download and use specific dat file by name")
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
		fmt.Printf("Available dat files (ref: %s):\n", *ref)
		for _, file := range files {
			if *friendly {
				fmt.Printf("  %s\n", getUserFriendlyName(file.Name))
			} else {
				fmt.Printf("  %s\n", file.Name)
			}
		}
		return
	}

	var datContent []byte
	var err error

	if *datName != "" {
		var files []GitHubFile
		files, err = listDatFiles(*ref, *ignoreTLS)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching dat list: %v\n", err)
			os.Exit(1)
		}

		var selectedFile *GitHubFile

		// First try exact match
		for _, file := range files {
			if file.Name == *datName {
				selectedFile = &file
				break
			}
		}

		// If no exact match, try fuzzy matching
		if selectedFile == nil {
			matches := findMatchingDatFiles(files, *datName)

			if len(matches) == 0 {
				fmt.Fprintf(os.Stderr, "No dat files found matching '%s'\n", *datName)
				os.Exit(1)
			} else if len(matches) == 1 {
				selectedFile = &matches[0]
			} else {
				fmt.Fprintf(os.Stderr, "Multiple dat files found matching '%s':\n", *datName)
				for _, match := range matches {
					fmt.Fprintf(os.Stderr, "  %s\n", match.Name)
				}
				os.Exit(1)
			}
		}

		cacheFile := filepath.Join(*cacheDir, selectedFile.Name)
		err = os.MkdirAll(*cacheDir, 0755)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating cache directory: %v\n", err)
			os.Exit(1)
		}

		if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", selectedFile.Name)
			err = downloadAndCacheDat(selectedFile.DownloadURL, cacheFile, *ignoreTLS)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error downloading dat file: %v\n", err)
				os.Exit(1)
			}
		}

		datContent, err = os.ReadFile(cacheFile)
	} else {
		datContent, err = os.ReadFile(*datFile)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading dat.xml: %v\n", err)
		os.Exit(1)
	}

	var dataFile DataFile
	err = xml.Unmarshal(datContent, &dataFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing dat.xml: %v\n", err)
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
