package dialog

// PickFolder opens a native OS folder selection dialog.
// An empty path with nil error means the user canceled.
func PickFolder(title string) (string, error) {
	return pickFolder(title)
}

// PickFile opens a native OS video file selection dialog.
// An empty path with nil error means the user canceled.
func PickFile(title string) (string, error) {
	return pickFile(title)
}

// PickImage opens a native OS image file selection dialog.
func PickImage(title string) (string, error) {
	return pickImage(title)
}
