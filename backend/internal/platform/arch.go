package platform

type Arch string

const (
	X64       Arch = "x64"
	ARM64     Arch = "arm64"
	Universal Arch = "universal"
)

func (a Arch) Valid() bool {
	switch a {
	case X64, ARM64, Universal:
		return true
	}
	return false
}
