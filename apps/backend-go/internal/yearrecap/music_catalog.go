package yearrecap

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// MusicCacheControl matches Python YEAR_RECAP_MUSIC_CACHE_CONTROL.
const MusicCacheControl = "public, max-age=31536000, immutable"

const musicKeyPrefix = "year_recap_music/v1/"

//go:embed data/year_recap_film_music.json
var musicCatalogJSON []byte

type filmMusicEntry struct {
	KinopoiskID  int     `json:"kinopoisk_id"`
	LoopFilename string  `json:"loop_filename"`
	Title        string  `json:"title"`
	SourceNote   string  `json:"source_note"`
	StartSec     float64 `json:"start_sec"`
}

func (e filmMusicEntry) assetKey() string {
	return musicKeyPrefix + strconvItoa(e.KinopoiskID) + ".mp3"
}

var (
	catalogOnce sync.Once
	catalog     map[int]filmMusicEntry
)

func filmMusicByKinopoiskID() map[int]filmMusicEntry {
	catalogOnce.Do(func() {
		var raw []filmMusicEntry
		_ = json.Unmarshal(musicCatalogJSON, &raw)
		catalog = make(map[int]filmMusicEntry, len(raw))
		for _, item := range raw {
			catalog[item.KinopoiskID] = item
		}
	})
	return catalog
}

// MusicAssetKey returns RustFS key for kinopoisk id when catalogued.
func MusicAssetKey(kinopoiskID int) (string, bool) {
	e, ok := filmMusicByKinopoiskID()[kinopoiskID]
	if !ok {
		return "", false
	}
	return e.assetKey(), true
}

func strconvItoa(n int) string {
	// avoid strconv import for tiny helper
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
