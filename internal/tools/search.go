package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

const (
	GoogleSearchURL = "https://www.googleapis.com/customsearch/v1"
	CacheFile       = "00_SUSTAV/CACHE/search_history.json"
)

// Struktura za Google Response (pojednostavljena)
type GoogleSearchResponse struct {
	Items []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Snippet string `json:"snippet"`
	} `json:"items"`
}

// Struktura za Cache
type CacheEntry struct {
	Query     string    `json:"query"`
	Result    string    `json:"result"`
	Timestamp time.Time `json:"timestamp"`
}

var searchMutex sync.Mutex

// PerformGoogleSearch izvršava pretragu uz provjeru cache-a
func PerformGoogleSearch(query, apiKey, cx string) (string, error) {
	if apiKey == "" || cx == "" {
		return "", fmt.Errorf("nedostaju API ključevi za pretraživanje (VALTER_SEARCH_KEY, VALTER_SEARCH_CX)")
	}

	// 1. Provjera Cache-a (Memorija)
	cachedResult := checkCache(query)
	if cachedResult != "" {
		style.SystemLog("SEARCH", fmt.Sprintf("Pronađeno u memoriji: '%s'", query))
		return "(REZULTAT IZ LOKALNE MEMORIJE):\n" + cachedResult, nil
	}

	// 2. Izvršavanje pravog upita (Oči)
	style.SystemLog("SEARCH", fmt.Sprintf("Izlazim na web: '%s'", query))
	
	params := url.Values{}
	params.Add("key", apiKey)
	params.Add("cx", cx)
	params.Add("q", query)
	params.Add("num", "5") // Daj nam 5 najboljih rezultata

	resp, err := http.Get(GoogleSearchURL + "?" + params.Encode())
	if err != nil {
		return "", fmt.Errorf("network greška: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Google API greška (%d): %s", resp.StatusCode, string(body))
	}

	var searchResp GoogleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return "", fmt.Errorf("greška pri parsiranju JSON-a: %v", err)
	}

	// 3. Formatiranje rezultata
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("REZULTATI PRETRAGE ZA: '%s'\n\n", query))
	
	if len(searchResp.Items) == 0 {
		sb.WriteString("Nema rezultata.")
	} else {
		for i, item := range searchResp.Items {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, item.Title))
			sb.WriteString(fmt.Sprintf("   URL: %s\n", item.Link))
			sb.WriteString(fmt.Sprintf("   INFO: %s\n\n", item.Snippet))
		}
	}
	
	finalResult := sb.String()

	// 4. Spremanje u Cache (Učenje)
	saveToCache(query, finalResult)

	return finalResult, nil
}

func checkCache(query string) string {
	searchMutex.Lock()
	defer searchMutex.Unlock()

	data, err := os.ReadFile(CacheFile)
	if err != nil {
		return ""
	}

	var cache []CacheEntry
	if err := json.Unmarshal(data, &cache); err != nil {
		return ""
	}

	// Normalizacija queryja (mala slova, trim)
	normQuery := strings.ToLower(strings.TrimSpace(query))

	for _, entry := range cache {
		if strings.ToLower(strings.TrimSpace(entry.Query)) == normQuery {
			// Cache vrijedi 7 dana
			if time.Since(entry.Timestamp) < 7*24*time.Hour {
				return entry.Result
			}
		}
	}
	return ""
}

func saveToCache(query, result string) {
	searchMutex.Lock()
	defer searchMutex.Unlock()

	// Učitaj stari cache
	var cache []CacheEntry
	data, err := os.ReadFile(CacheFile)
	if err == nil {
		_ = json.Unmarshal(data, &cache)
	}

	// Dodaj novi entry
	cache = append(cache, CacheEntry{
		Query:     query,
		Result:    result,
		Timestamp: time.Now(),
	})

	// Održavanje veličine (zadnjih 100 pretraga)
	if len(cache) > 100 {
		cache = cache[len(cache)-100:]
	}

	// Zapiši natrag
	updatedData, _ := json.MarshalIndent(cache, "", "  ")
	
	// Osiguraj direktorij
	_ = os.MkdirAll(filepath.Dir(CacheFile), 0755)
	_ = os.WriteFile(CacheFile, updatedData, 0644)
}
