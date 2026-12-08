package platform

type Platform string

const (
	Linux   Platform = "linux"
	Windows Platform = "windows"
	MacOS   Platform = "macos"
	Android Platform = "android"
	IOS     Platform = "ios"
)

func (p Platform) Valid() bool {
	switch p {
	case Linux, Windows, MacOS, Android, IOS:
		return true
	}
	return false
}
