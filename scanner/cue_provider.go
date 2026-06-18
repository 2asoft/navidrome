package scanner

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/metadata"
)

const cueProviderName = "cue"

type cueProvider struct{}

func newCUEProvider() VirtualTrackProvider       { return cueProvider{} }
func (cueProvider) Name() string                 { return cueProviderName }
func (cueProvider) Version() string              { return "v1" }
func (cueProvider) FileExtensions() []string     { return []string{".cue"} }
func (cueProvider) RawTagNames() []model.TagName { return []model.TagName{model.TagName("cuesheet")} }

func (p cueProvider) Discover(_ context.Context, req DiscoverRequest) (*DiscoverResponse, error) {
	resp := &DiscoverResponse{}
	seenCueSheets := map[string]struct{}{}
	for _, file := range req.Files {
		if file.Kind != FolderFileProviderDependency || !strings.EqualFold(file.Ext, ".cue") {
			continue
		}
		tracks, deps, warnings := p.discoverCueText(req, file.Path, path.Dir(file.Path), file.Text, false)
		p.appendUniqueCueOutput(resp, seenCueSheets, file.Text, tracks, deps, warnings)
	}
	for audioPath, md := range req.Audio {
		for _, text := range md.RawStrings(model.TagName("cuesheet")) {
			tracks, deps, warnings := p.discoverCueText(req, audioPath+"#cuesheet", path.Dir(audioPath), text, true)
			p.appendUniqueCueOutput(resp, seenCueSheets, text, tracks, deps, warnings)
		}
	}
	return resp, nil
}

func (p cueProvider) appendUniqueCueOutput(resp *DiscoverResponse, seen map[string]struct{}, text string, tracks []VirtualTrack, deps []model.MediaSegmentDependency, warnings []string) {
	if len(tracks) == 0 {
		resp.Warnings = append(resp.Warnings, warnings...)
		return
	}
	key := cueDedupKey(text, tracks)
	if _, ok := seen[key]; ok {
		return
	}
	seen[key] = struct{}{}
	resp.Tracks = append(resp.Tracks, tracks...)
	resp.Dependencies = append(resp.Dependencies, deps...)
	resp.Warnings = append(resp.Warnings, warnings...)
}

func cueDedupKey(text string, tracks []VirtualTrack) string {
	sources := make([]string, 0, len(tracks))
	for _, track := range tracks {
		sources = append(sources, track.SourcePath)
	}
	sort.Strings(sources)
	sum := sha256.Sum256([]byte(normalizeCueText(text)))
	return fmt.Sprintf("%x:%s", sum, strings.Join(sources, "\x00"))
}

func normalizeCueText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (p cueProvider) discoverCueText(req DiscoverRequest, cuePath, cueDir, text string, embedded bool) ([]VirtualTrack, []model.MediaSegmentDependency, []string) {
	if strings.TrimSpace(text) == "" {
		return nil, nil, []string{fmt.Sprintf("empty CUE sheet: %s", cuePath)}
	}
	sheet, err := parseCueSheet(text)
	if err != nil {
		return nil, nil, []string{fmt.Sprintf("malformed CUE sheet %s: %v", cuePath, err)}
	}
	tracks := make([]VirtualTrack, 0, len(sheet.Tracks))
	deps := make([]model.MediaSegmentDependency, 0, len(sheet.Tracks)*2)
	warnings := make([]string, 0)
	for i, tr := range sheet.Tracks {
		sourcePath := tr.File
		if embedded {
			sourcePath = strings.TrimSuffix(cuePath, "#cuesheet")
		}
		if sourcePath == "" {
			warnings = append(warnings, fmt.Sprintf("CUE track %d has no FILE in %s", tr.Number, cuePath))
			continue
		}
		if !path.IsAbs(sourcePath) && !strings.Contains(sourcePath, "/") {
			sourcePath = path.Clean(path.Join(cueDir, sourcePath))
		} else {
			sourcePath = path.Clean(sourcePath)
		}
		if strings.HasPrefix(sourcePath, "../") || sourcePath == "." || path.IsAbs(sourcePath) {
			warnings = append(warnings, fmt.Sprintf("CUE track %d source escapes library: %s", tr.Number, sourcePath))
			continue
		}
		start := frame75Duration(tr.Index01)
		end, ok := p.trackEnd(req.Audio, sheet.Tracks, i, sourcePath)
		if !ok || end <= start {
			warnings = append(warnings, fmt.Sprintf("CUE track %d has no valid end in %s", tr.Number, cuePath))
			continue
		}
		providerKey := fmt.Sprintf("cue:%d:%s:%s:%02d:%d", req.Library.ID, cuePath, sourcePath, tr.Number, tr.Index01)
		data, _ := json.Marshal(map[string]any{"cuePath": cuePath, "embedded": embedded, "file": sourcePath, "track": tr.Number})
		vt := VirtualTrack{
			ProviderKey:     providerKey,
			SourcePath:      sourcePath,
			Tags:            tr.rawTags(sheet),
			Start:           start,
			End:             end,
			StartFrame75:    &tr.Index01,
			EndFrame75:      durationFrame75Ptr(end),
			ProviderData:    data,
			HideSourceTrack: true,
		}
		tracks = append(tracks, vt)
		kind := model.MediaSegmentDependencySidecar
		depPath := cuePath
		if embedded {
			kind = model.MediaSegmentDependencyTag
			depPath = sourcePath
		}
		deps = append(deps,
			model.MediaSegmentDependency{ProviderName: cueProviderName, ProviderKey: providerKey, LibraryID: req.Library.ID, Path: depPath, Kind: kind},
			model.MediaSegmentDependency{ProviderName: cueProviderName, ProviderKey: providerKey, LibraryID: req.Library.ID, Path: sourcePath, Kind: model.MediaSegmentDependencyAudio},
		)
	}
	return tracks, deps, warnings
}

func (p cueProvider) trackEnd(audio map[string]metadata.Metadata, tracks []cueTrack, idx int, sourcePath string) (time.Duration, bool) {
	for j := idx + 1; j < len(tracks); j++ {
		if tracks[j].File == tracks[idx].File && tracks[j].Index01 > tracks[idx].Index01 {
			return frame75Duration(tracks[j].Index01), true
		}
		if tracks[j].File != tracks[idx].File {
			break
		}
	}
	if md, ok := audio[sourcePath]; ok && md.AudioProperties().Duration > 0 {
		return md.AudioProperties().Duration, true
	}
	return 0, false
}

type cueSheet struct {
	Title     string
	Performer string
	Genre     string
	Date      string
	Tracks    []cueTrack
}

type cueTrack struct {
	Number    int
	File      string
	Title     string
	Performer string
	ISRC      string
	Index00   *int64
	Index01   int64
}

var cueLine = regexp.MustCompile(`^([A-Z0-9_]+)(?:\s+(.*))?$`)

func parseCueSheet(text string) (*cueSheet, error) {
	sheet := &cueSheet{}
	currentFile := ""
	var current *cueTrack
	for lineNo, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "REM ") && !strings.HasPrefix(line, "REM GENRE") && !strings.HasPrefix(line, "REM DATE") {
			continue
		}
		m := cueLine.FindStringSubmatch(line)
		if len(m) == 0 {
			return nil, fmt.Errorf("line %d: invalid syntax", lineNo+1)
		}
		cmd, arg := m[1], strings.TrimSpace(m[2])
		switch cmd {
		case "FILE":
			name, _, err := parseCueQuotedArg(arg)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo+1, err)
			}
			currentFile = name
		case "TRACK":
			parts := strings.Fields(arg)
			if len(parts) == 0 {
				return nil, fmt.Errorf("line %d: TRACK missing number", lineNo+1)
			}
			n, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid track number", lineNo+1)
			}
			sheet.Tracks = append(sheet.Tracks, cueTrack{Number: n, File: currentFile})
			current = &sheet.Tracks[len(sheet.Tracks)-1]
		case "TITLE":
			value, _, err := parseCueQuotedArg(arg)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo+1, err)
			}
			if current != nil {
				current.Title = value
			} else {
				sheet.Title = value
			}
		case "PERFORMER":
			value, _, err := parseCueQuotedArg(arg)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo+1, err)
			}
			if current != nil {
				current.Performer = value
			} else {
				sheet.Performer = value
			}
		case "ISRC":
			if current != nil {
				current.ISRC = arg
			}
		case "INDEX":
			if current == nil {
				return nil, fmt.Errorf("line %d: INDEX before TRACK", lineNo+1)
			}
			parts := strings.Fields(arg)
			if len(parts) != 2 {
				return nil, fmt.Errorf("line %d: invalid INDEX", lineNo+1)
			}
			frame, err := parseCueTime(parts[1])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo+1, err)
			}
			switch parts[0] {
			case "00":
				current.Index00 = &frame
			case "01":
				current.Index01 = frame
			}
		case "REM":
			parts := strings.Fields(arg)
			if len(parts) >= 2 && parts[0] == "GENRE" {
				sheet.Genre = strings.Join(parts[1:], " ")
			}
			if len(parts) >= 2 && parts[0] == "DATE" {
				sheet.Date = parts[1]
			}
		}
	}
	if len(sheet.Tracks) == 0 {
		return nil, fmt.Errorf("no tracks")
	}
	for _, tr := range sheet.Tracks {
		if tr.Index01 < 0 {
			return nil, fmt.Errorf("track %d missing INDEX 01", tr.Number)
		}
	}
	sort.SliceStable(sheet.Tracks, func(i, j int) bool { return sheet.Tracks[i].Number < sheet.Tracks[j].Number })
	return sheet, nil
}

func parseCueQuotedArg(arg string) (string, string, error) {
	if !strings.HasPrefix(arg, "\"") {
		return strings.Fields(arg)[0], strings.TrimSpace(strings.TrimPrefix(arg, strings.Fields(arg)[0])), nil
	}
	end := strings.Index(arg[1:], "\"")
	if end < 0 {
		return "", "", fmt.Errorf("unterminated quoted string")
	}
	value := arg[1 : end+1]
	return value, strings.TrimSpace(arg[end+2:]), nil
}

func parseCueTime(s string) (int64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid cue time %q", s)
	}
	mm, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	ss, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	ff, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, err
	}
	if ss < 0 || ss >= 60 || ff < 0 || ff >= 75 {
		return 0, fmt.Errorf("invalid cue time %q", s)
	}
	return int64((mm*60+ss)*75 + ff), nil
}

func frame75Duration(frame int64) time.Duration { return time.Duration(frame) * time.Second / 75 }
func durationFrame75Ptr(d time.Duration) *int64 { v := int64(d * 75 / time.Second); return &v }

func (tr cueTrack) rawTags(sheet *cueSheet) model.RawTags {
	trackPerformer := tr.Performer
	if trackPerformer == "" {
		trackPerformer = sheet.Performer
	}
	albumPerformer := sheet.Performer
	if albumPerformer == "" {
		albumPerformer = trackPerformer
	}
	title := tr.Title
	if title == "" {
		title = fmt.Sprintf("Track %02d", tr.Number)
	}
	album := sheet.Title
	if album == "" {
		album = "Unknown Album"
	}
	tags := model.RawTags{
		string(model.TagTitle):       {title},
		string(model.TagAlbum):       {album},
		string(model.TagTrackNumber): {strconv.Itoa(tr.Number)},
	}
	if trackPerformer != "" {
		tags[string(model.TagTrackArtist)] = []string{trackPerformer}
	}
	if albumPerformer != "" {
		tags[string(model.TagAlbumArtist)] = []string{albumPerformer}
	}
	if sheet.Genre != "" {
		tags[string(model.TagGenre)] = []string{sheet.Genre}
	}
	if sheet.Date != "" {
		tags[string(model.TagRecordingDate)] = []string{sheet.Date}
	}
	if tr.ISRC != "" {
		tags[string(model.TagISRC)] = []string{tr.ISRC}
	}
	return tags
}
