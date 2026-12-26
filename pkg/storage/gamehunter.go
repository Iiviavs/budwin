package storage

// Keep the API for older clients, but fail closed: folder names do not prove
// duplication, and launcher staging directories may contain active downloads.
type GameDuplicateItem struct {
	ID          string  `json:"id"`
	GameName    string  `json:"gameName"`
	Category    string  `json:"category"`
	Path        string  `json:"path"`
	SizeMb      float64 `json:"sizeMb"`
	Description string  `json:"description"`
}
type GameHunterScanResult struct {
	TotalDuplicateMb float64             `json:"totalDuplicateMb"`
	Items            []GameDuplicateItem `json:"items"`
	DisabledReason   string              `json:"disabledReason"`
}

func ScanGameDuplicates() GameHunterScanResult {
	return GameHunterScanResult{Items: []GameDuplicateItem{}, DisabledReason: "Game cleanup is disabled: installer folders and active downloads cannot be verified as disposable."}
}
func PurgeGameDuplicates(itemID string) float64 { return 0 }
