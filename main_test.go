package main

import (
	"os"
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
