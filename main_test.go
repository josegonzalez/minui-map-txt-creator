package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetUserFriendlyName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat",
			"Arcade",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, NES Games only).dat",
			"NES Games",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, Megadrive only).dat",
			"Megadrive",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, NeoGeo Pocket Games only).dat",
			"NeoGeo Pocket Games",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, ZX Spectrum Games only).dat",
			"ZX Spectrum Games",
		},
		{
			"some-other-file.dat",
			"some-other-file.dat",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, No Only).dat",
			"No Only",
		},
	}

	for _, test := range tests {
		result := getUserFriendlyName(test.input)
		if result != test.expected {
			t.Errorf("getUserFriendlyName(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestFindMatchingDatFiles(t *testing.T) {
	files := []GitHubFile{
		{Name: "FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		{Name: "FinalBurn Neo (ClrMame Pro XML, NES Games only).dat"},
		{Name: "FinalBurn Neo (ClrMame Pro XML, Megadrive only).dat"},
		{Name: "FinalBurn Neo (ClrMame Pro XML, NeoGeo Pocket Games only).dat"},
		{Name: "FinalBurn Neo (ClrMame Pro XML, ZX Spectrum Games only).dat"},
	}

	tests := []struct {
		query    string
		expected []string
	}{
		{
			"Arcade",
			[]string{"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		},
		{
			"Neo",
			[]string{
				"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat",
				"FinalBurn Neo (ClrMame Pro XML, Megadrive only).dat",
				"FinalBurn Neo (ClrMame Pro XML, NES Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, NeoGeo Pocket Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, ZX Spectrum Games only).dat",
			},
		},
		{
			"Games",
			[]string{
				"FinalBurn Neo (ClrMame Pro XML, NES Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, NeoGeo Pocket Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, ZX Spectrum Games only).dat",
			},
		},
		{
			"nonexistent",
			[]string{},
		},
		{
			"",
			[]string{
				"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat",
				"FinalBurn Neo (ClrMame Pro XML, Megadrive only).dat",
				"FinalBurn Neo (ClrMame Pro XML, NES Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, NeoGeo Pocket Games only).dat",
				"FinalBurn Neo (ClrMame Pro XML, ZX Spectrum Games only).dat",
			},
		},
	}

	for _, test := range tests {
		result := findMatchingDatFiles(files, test.query)
		if len(result) != len(test.expected) {
			t.Errorf("findMatchingDatFiles(%q) returned %d results, expected %d", test.query, len(result), len(test.expected))
			continue
		}

		for i, file := range result {
			if file.Name != test.expected[i] {
				t.Errorf("findMatchingDatFiles(%q)[%d] = %q, expected %q", test.query, i, file.Name, test.expected[i])
			}
		}
	}
}

func TestCreateHTTPClient(t *testing.T) {
	// Test with TLS verification enabled
	client := createHTTPClient(false)
	if client.Transport != nil {
		t.Error("Expected nil Transport when ignoreTLS is false")
	}

	// Test with TLS verification disabled
	client = createHTTPClient(true)
	if client.Transport == nil {
		t.Error("Expected non-nil Transport when ignoreTLS is true")
	}
}

func TestProcessGameDescription(t *testing.T) {
	tests := []struct {
		description string
		isBios      string
		expected    string
	}{
		{
			"Arcade Game",
			"no",
			"Arcade Game",
		},
		{
			"Arcade Game",
			"",
			"Arcade Game",
		},
		{
			"System BIOS",
			"yes",
			".System BIOS",
		},
		{
			".System BIOS",
			"no",
			"System BIOS",
		},
		{
			".System BIOS",
			"",
			"System BIOS",
		},
		{
			"System BIOS",
			"yes",
			".System BIOS",
		},
		{
			"..Multiple Dots",
			"no",
			"Multiple Dots",
		},
		{
			"..Multiple Dots",
			"",
			"Multiple Dots",
		},
	}

	for _, test := range tests {
		result := processGameDescription(test.description, test.isBios)
		if result != test.expected {
			t.Errorf("processGameDescription(%q, %q) = %q, expected %q", test.description, test.isBios, result, test.expected)
		}
	}
}

func TestGetUserFriendlyNameEdgeCases(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"",
			"",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, ).dat",
			"",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, Test only).dat",
			"Test",
		},
		{
			"FinalBurn Neo (ClrMame Pro XML, Test).dat",
			"Test",
		},
		{
			"not-a-dat-file.txt",
			"not-a-dat-file.txt",
		},
	}

	for _, test := range tests {
		result := getUserFriendlyName(test.input)
		if result != test.expected {
			t.Errorf("getUserFriendlyName(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestFindMatchingDatFilesCaseInsensitive(t *testing.T) {
	files := []GitHubFile{
		{Name: "FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		{Name: "FinalBurn Neo (ClrMame Pro XML, NES Games only).dat"},
	}

	tests := []struct {
		query    string
		expected []string
	}{
		{
			"ARCADE",
			[]string{"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		},
		{
			"arcade",
			[]string{"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		},
		{
			"Arcade",
			[]string{"FinalBurn Neo (ClrMame Pro XML, Arcade only).dat"},
		},
		{
			"GAMES",
			[]string{"FinalBurn Neo (ClrMame Pro XML, NES Games only).dat"},
		},
	}

	for _, test := range tests {
		result := findMatchingDatFiles(files, test.query)
		if len(result) != len(test.expected) {
			t.Errorf("findMatchingDatFiles(%q) returned %d results, expected %d", test.query, len(result), len(test.expected))
			continue
		}

		for i, file := range result {
			if file.Name != test.expected[i] {
				t.Errorf("findMatchingDatFiles(%q)[%d] = %q, expected %q", test.query, i, file.Name, test.expected[i])
			}
		}
	}
}

func TestGetMapTxtContents(t *testing.T) {
	// Create test data
	dataFile := DataFile{
		Games: []Game{
			{Name: "88games", IsBios: "", Description: "'88 Games"},
			{Name: "bubsys", IsBios: "yes", Description: "Bubble System BIOS"},
			{Name: "nonexistent", IsBios: "", Description: "Non-existent Game"},
		},
	}

	// Create mock directory entries
	files := []os.DirEntry{
		&mockDirEntry{name: "88games.zip", isDir: false},
		&mockDirEntry{name: "bubsys.zip", isDir: false},
		&mockDirEntry{name: "notfound.zip", isDir: false},
		&mockDirEntry{name: ".hidden.zip", isDir: false},
		&mockDirEntry{name: "map.txt", isDir: false},
		&mockDirEntry{name: "subdir", isDir: true},
	}

	result := getMapTxtContents(dataFile, files)

	expected := "88games.zip\t'88 Games\nbubsys.zip\t.Bubble System BIOS\n"

	if result != expected {
		t.Errorf("getMapTxtContents() = %q, expected %q", result, expected)
	}
}

func TestGetMapTxtContentsEmpty(t *testing.T) {
	dataFile := DataFile{Games: []Game{}}
	files := []os.DirEntry{}

	result := getMapTxtContents(dataFile, files)

	if result != "" {
		t.Errorf("getMapTxtContents() with empty data = %q, expected empty string", result)
	}
}

func TestGetMapTxtContentsNoMatches(t *testing.T) {
	dataFile := DataFile{
		Games: []Game{
			{Name: "game1", IsBios: "", Description: "Game 1"},
		},
	}

	files := []os.DirEntry{
		&mockDirEntry{name: "different.zip", isDir: false},
	}

	result := getMapTxtContents(dataFile, files)

	if result != "" {
		t.Errorf("getMapTxtContents() with no matches = %q, expected empty string", result)
	}
}

func TestGetMapTxtContentsWithDots(t *testing.T) {
	dataFile := DataFile{
		Games: []Game{
			{Name: "game1", IsBios: "", Description: ".Game with dots"},
			{Name: "game2", IsBios: "yes", Description: "BIOS Game"},
		},
	}

	files := []os.DirEntry{
		&mockDirEntry{name: "game1.zip", isDir: false},
		&mockDirEntry{name: "game2.zip", isDir: false},
	}

	result := getMapTxtContents(dataFile, files)

	expected := "game1.zip\tGame with dots\ngame2.zip\t.BIOS Game\n"

	if result != expected {
		t.Errorf("getMapTxtContents() = %q, expected %q", result, expected)
	}
}

// mockDirEntry implements os.DirEntry for testing
type mockDirEntry struct {
	name  string
	isDir bool
}

func (m *mockDirEntry) Name() string               { return m.name }
func (m *mockDirEntry) IsDir() bool                { return m.isDir }
func (m *mockDirEntry) Type() os.FileMode          { return 0 }
func (m *mockDirEntry) Info() (os.FileInfo, error) { return nil, nil }

func TestMergeDataFiles(t *testing.T) {
	dataFile1 := DataFile{
		Games: []Game{
			{Name: "game1", IsBios: "", Description: "Game 1"},
			{Name: "game2", IsBios: "yes", Description: "BIOS Game 2"},
		},
	}

	dataFile2 := DataFile{
		Games: []Game{
			{Name: "game2", IsBios: "no", Description: "Regular Game 2"}, // Duplicate name, should be ignored
			{Name: "game3", IsBios: "", Description: "Game 3"},
		},
	}

	dataFile3 := DataFile{
		Games: []Game{
			{Name: "game4", IsBios: "yes", Description: "BIOS Game 4"},
		},
	}

	merged := mergeDataFiles([]DataFile{dataFile1, dataFile2, dataFile3})

	// Should have 4 unique games
	if len(merged.Games) != 4 {
		t.Errorf("Expected 4 games, got %d", len(merged.Games))
	}

	// Create a map for easier testing
	gameMap := make(map[string]Game)
	for _, game := range merged.Games {
		gameMap[game.Name] = game
	}

	// Check that duplicates are handled correctly (first occurrence wins)
	if gameMap["game2"].IsBios != "yes" {
		t.Errorf("Expected game2 to be BIOS (first occurrence), got IsBios=%s", gameMap["game2"].IsBios)
	}

	// Check that all games are present
	expectedGames := []string{"game1", "game2", "game3", "game4"}
	for _, expectedGame := range expectedGames {
		if _, exists := gameMap[expectedGame]; !exists {
			t.Errorf("Expected game %s to be present in merged data", expectedGame)
		}
	}
}

func TestMergeDataFilesEmpty(t *testing.T) {
	merged := mergeDataFiles([]DataFile{})

	if len(merged.Games) != 0 {
		t.Errorf("Expected 0 games for empty input, got %d", len(merged.Games))
	}
}

func TestMergeDataFilesSingle(t *testing.T) {
	dataFile := DataFile{
		Games: []Game{
			{Name: "game1", IsBios: "", Description: "Game 1"},
			{Name: "game2", IsBios: "yes", Description: "BIOS Game 2"},
		},
	}

	merged := mergeDataFiles([]DataFile{dataFile})

	if len(merged.Games) != 2 {
		t.Errorf("Expected 2 games, got %d", len(merged.Games))
	}

	// Create a map for easier testing
	gameMap := make(map[string]Game)
	for _, game := range merged.Games {
		gameMap[game.Name] = game
	}

	if gameMap["game1"].Description != "Game 1" {
		t.Errorf("Expected game1 description to be 'Game 1', got '%s'", gameMap["game1"].Description)
	}

	if gameMap["game2"].IsBios != "yes" {
		t.Errorf("Expected game2 to be BIOS, got IsBios=%s", gameMap["game2"].IsBios)
	}
}

func TestGetDataFileLocal(t *testing.T) {
	// Create a temporary dat file for testing
	tempFile, err := os.CreateTemp("", "test_*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	// Write test XML content
	testXML := `<?xml version="1.0"?>
<datafile>
	<game name="testgame" isbios="no">
		<description>Test Game</description>
	</game>
	<game name="testbios" isbios="yes">
		<description>Test BIOS</description>
	</game>
</datafile>`

	_, err = tempFile.WriteString(testXML)
	if err != nil {
		t.Fatalf("Failed to write test XML: %v", err)
	}
	tempFile.Close()

	// Test reading local dat file
	config := &Config{
		DatFiles:  []string{tempFile.Name()},
		DatNames:  []string{},
		AllDats:   false,
		Ref:       "",
		IgnoreTLS: false,
		CacheDir:  "",
	}
	dataFile, err := getDataFile(config)
	if err != nil {
		t.Fatalf("getDataFile failed: %v", err)
	}

	if len(dataFile.Games) != 2 {
		t.Errorf("Expected 2 games, got %d", len(dataFile.Games))
	}

	// Create a map for easier testing
	gameMap := make(map[string]Game)
	for _, game := range dataFile.Games {
		gameMap[game.Name] = game
	}

	if gameMap["testgame"].Description != "Test Game" {
		t.Errorf("Expected testgame description to be 'Test Game', got '%s'", gameMap["testgame"].Description)
	}

	if gameMap["testbios"].IsBios != "yes" {
		t.Errorf("Expected testbios to be BIOS, got IsBios=%s", gameMap["testbios"].IsBios)
	}
}

func TestGetDataFileLocalNotFound(t *testing.T) {
	// Test with non-existent file
	config := &Config{
		DatFiles:  []string{"nonexistent.xml"},
		DatNames:  []string{},
		AllDats:   false,
		Ref:       "",
		IgnoreTLS: false,
		CacheDir:  "",
	}
	_, err := getDataFile(config)
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}

	if !strings.Contains(err.Error(), "error reading dat file") {
		t.Errorf("Expected error about reading dat file, got: %v", err)
	}
}

func TestGetDataFileInvalidXML(t *testing.T) {
	// Create a temporary file with invalid XML
	tempFile, err := os.CreateTemp("", "test_*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	// Write invalid XML content
	_, err = tempFile.WriteString("invalid xml content")
	if err != nil {
		t.Fatalf("Failed to write invalid XML: %v", err)
	}
	tempFile.Close()

	// Test parsing invalid XML
	config := &Config{
		DatFiles:  []string{tempFile.Name()},
		DatNames:  []string{},
		AllDats:   false,
		Ref:       "",
		IgnoreTLS: false,
		CacheDir:  "",
	}
	_, err = getDataFile(config)
	if err == nil {
		t.Error("Expected error for invalid XML, got nil")
	}

	if !strings.Contains(err.Error(), "error parsing dat file") {
		t.Errorf("Expected error about parsing dat file, got: %v", err)
	}
}

func TestProcessMultipleDatFilesEmpty(t *testing.T) {
	// Test the error case when no dat files are specified
	_, err := processMultipleDatFiles([]string{}, "", false, os.TempDir())
	if err == nil {
		t.Error("Expected error for empty dat names, got nil")
	}

	if !strings.Contains(err.Error(), "no dat files could be processed") {
		t.Errorf("Expected error about no dat files processed, got: %v", err)
	}
}

func TestCmdVersion(t *testing.T) {
	err := cmdVersion()
	if err != nil {
		t.Errorf("cmdVersion() should not return an error, got: %v", err)
	}
}

func TestCmdList(t *testing.T) {
	// This test would require mocking HTTP requests, which is complex
	// For now, we'll test the error case with invalid config
	config := &Config{
		Ref:       "invalid-ref",
		IgnoreTLS: false,
		Friendly:  false,
	}

	err := cmdList(config)
	if err == nil {
		t.Error("Expected error for invalid ref, got nil")
	}

	if !strings.Contains(err.Error(), "error listing dat files") {
		t.Errorf("Expected error about listing dat files, got: %v", err)
	}
}

func TestCmdGenerateMapTxt(t *testing.T) {
	// Create a temporary dat file for testing
	tempFile, err := os.CreateTemp("", "test_*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	// Write test XML content
	testXML := `<?xml version="1.0"?>
<datafile>
	<game name="testgame" isbios="no">
		<description>Test Game</description>
	</game>
</datafile>`

	_, err = tempFile.WriteString(testXML)
	if err != nil {
		t.Fatalf("Failed to write test XML: %v", err)
	}
	tempFile.Close()

	// Create a temporary ROMs directory
	tempRomsDir, err := os.MkdirTemp("", "test_roms_*")
	if err != nil {
		t.Fatalf("Failed to create temp ROMs directory: %v", err)
	}
	defer os.RemoveAll(tempRomsDir)

	// Create a test ROM file
	testRomFile, err := os.Create(filepath.Join(tempRomsDir, "testgame.zip"))
	if err != nil {
		t.Fatalf("Failed to create test ROM file: %v", err)
	}
	testRomFile.Close()

	// Create a temporary output file
	tempOutputFile, err := os.CreateTemp("", "test_output_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp output file: %v", err)
	}
	defer os.Remove(tempOutputFile.Name())
	tempOutputFile.Close()

	config := &Config{
		RomsDir:   tempRomsDir,
		DatFiles:  []string{tempFile.Name()},
		MapFile:   tempOutputFile.Name(),
		DatNames:  []string{},
		AllDats:   false,
		Ref:       "",
		IgnoreTLS: false,
		CacheDir:  os.TempDir(),
	}

	err = cmdGenerateMapTxt(config)
	if err != nil {
		t.Errorf("cmdGenerateMapTxt() should not return an error, got: %v", err)
	}

	// Check that the output file was created and has content
	content, err := os.ReadFile(tempOutputFile.Name())
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expectedContent := "testgame.zip\tTest Game\n"
	if string(content) != expectedContent {
		t.Errorf("Expected output content %q, got %q", expectedContent, string(content))
	}
}

func TestProcessMultipleLocalDatFiles(t *testing.T) {
	// Create first temporary dat file
	tempFile1, err := os.CreateTemp("", "test1_*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile1.Name())

	testXML1 := `<?xml version="1.0"?>
<datafile>
	<game name="game1" isbios="no">
		<description>Game 1</description>
	</game>
	<game name="game2" isbios="yes">
		<description>BIOS Game 2</description>
	</game>
</datafile>`

	_, err = tempFile1.WriteString(testXML1)
	if err != nil {
		t.Fatalf("Failed to write test XML: %v", err)
	}
	tempFile1.Close()

	// Create second temporary dat file
	tempFile2, err := os.CreateTemp("", "test2_*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile2.Name())

	testXML2 := `<?xml version="1.0"?>
<datafile>
	<game name="game2" isbios="no">
		<description>Regular Game 2</description>
	</game>
	<game name="game3" isbios="no">
		<description>Game 3</description>
	</game>
</datafile>`

	_, err = tempFile2.WriteString(testXML2)
	if err != nil {
		t.Fatalf("Failed to write test XML: %v", err)
	}
	tempFile2.Close()

	// Test processing multiple local dat files
	dataFile, err := processMultipleLocalDatFiles([]string{tempFile1.Name(), tempFile2.Name()})
	if err != nil {
		t.Fatalf("processMultipleLocalDatFiles failed: %v", err)
	}

	// Should have 3 unique games (game2 from first file should be kept)
	if len(dataFile.Games) != 3 {
		t.Errorf("Expected 3 games, got %d", len(dataFile.Games))
	}

	// Create a map for easier testing
	gameMap := make(map[string]Game)
	for _, game := range dataFile.Games {
		gameMap[game.Name] = game
	}

	// Check that game2 from first file is kept (BIOS version)
	if gameMap["game2"].IsBios != "yes" {
		t.Errorf("Expected game2 to be BIOS (first occurrence), got IsBios=%s", gameMap["game2"].IsBios)
	}

	// Check that all games are present
	expectedGames := []string{"game1", "game2", "game3"}
	for _, expectedGame := range expectedGames {
		if _, exists := gameMap[expectedGame]; !exists {
			t.Errorf("Expected game %s to be present in merged data", expectedGame)
		}
	}
}

func TestProcessMultipleLocalDatFilesNotFound(t *testing.T) {
	// Test with non-existent file
	_, err := processMultipleLocalDatFiles([]string{"nonexistent.xml"})
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}

	if !strings.Contains(err.Error(), "error reading dat file") {
		t.Errorf("Expected error about reading dat file, got: %v", err)
	}
}
