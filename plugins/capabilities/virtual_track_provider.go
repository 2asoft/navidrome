package capabilities

// VirtualTrackProvider discovers virtual tracks backed by media file segments.
//
//nd:capability name=virtualTrackProvider required=true
type VirtualTrackProvider interface {
	// DiscoverVirtualTracks inspects one scanner folder and emits virtual tracks plus dependencies.
	//nd:export name=nd_virtual_tracks_discover
	DiscoverVirtualTracks(DiscoverVirtualTracksRequest) (DiscoverVirtualTracksResponse, error)
}

// DiscoverVirtualTracksRequest is sent once per changed scanner folder.
type DiscoverVirtualTracksRequest struct {
	Library LibraryInfo      `json:"library"`
	Folder  FolderInfo       `json:"folder"`
	Files   []FolderFileInfo `json:"files"`
	Audio   []AudioMetadata  `json:"audio"`
}

type LibraryInfo struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

type FolderInfo struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type FolderFileInfo struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Ext     string `json:"ext"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
	Kind    string `json:"kind"`
	Text    string `json:"text,omitempty"`
}

type AudioMetadata struct {
	Path     string            `json:"path"`
	Duration float64           `json:"duration"`
	Tags     map[string]string `json:"tags"`
	RawTags  map[string]string `json:"rawTags"`
}

type DiscoverVirtualTracksResponse struct {
	Tracks       []VirtualTrackInfo  `json:"tracks"`
	Dependencies []SegmentDependency `json:"dependencies"`
	Warnings     []string            `json:"warnings"`
}

type VirtualTrackInfo struct {
	ProviderKey     string            `json:"providerKey"`
	SourcePath      string            `json:"sourcePath"`
	Tags            map[string]string `json:"tags"`
	Start           float64           `json:"start"`
	End             float64           `json:"end"`
	StartFrame75    *int64            `json:"startFrame75,omitempty"`
	EndFrame75      *int64            `json:"endFrame75,omitempty"`
	ProviderData    map[string]any    `json:"providerData"`
	HideSourceTrack bool              `json:"hideSourceTrack"`
}

type SegmentDependency struct {
	ProviderKey string `json:"providerKey"`
	Path        string `json:"path"`
	Kind        string `json:"kind"`
}
