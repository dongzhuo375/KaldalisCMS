package router

// MediaOptions holds the media-related runtime configuration the router needs
// to wire up uploads, static serving, and the MediaService. Values come from
// AppConfig.Media (which is in turn populated by viper: yaml → env → defaults).
type MediaOptions struct {
	UploadDir        string
	MaxUploadSizeMB  int64
	PublicBaseURL    string
	MaxFilenameBytes int
}
