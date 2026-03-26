//go:build windows
// +build windows

package win32linktypes

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

type Type int

const (
	TypeUnknown Type = iota
	TypeNormal
	TypeFileSymlink
	TypeDirectorySymlink
	TypeJunction
	TypeOtherReparsePoint
)

// FileAttributeTagInfo mirrors FILE_ATTRIBUTE_TAG_INFO
type FileAttributeTagInfo struct {
	FileAttributes uint32
	ReparseTag     uint32
}

func GetType(path string) (Type, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return TypeUnknown, err
	}

	h, err := windows.CreateFile(
		p,
		windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return TypeUnknown, err
	}
	defer windows.CloseHandle(h)

	var faInfo FileAttributeTagInfo
	err = windows.GetFileInformationByHandleEx(
		h,
		windows.FileAttributeTagInfo,
		(*byte)(unsafe.Pointer(&faInfo)),
		uint32(unsafe.Sizeof(faInfo)),
	)
	if err != nil {
		return TypeUnknown, err
	}

	isDir := (faInfo.FileAttributes & windows.FILE_ATTRIBUTE_DIRECTORY) != 0
	isReparse := (faInfo.FileAttributes & windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0

	if !isReparse {
		return TypeNormal, nil
	}

	switch faInfo.ReparseTag {
	case windows.IO_REPARSE_TAG_SYMLINK:
		if isDir {
			return TypeDirectorySymlink, nil
		}
		return TypeFileSymlink, nil
	case windows.IO_REPARSE_TAG_MOUNT_POINT:
		return TypeJunction, nil
	default:
		return TypeOtherReparsePoint, nil
	}
}

func (t Type) String() string {
	switch t {
	case TypeNormal:
		return "Normal"
	case TypeFileSymlink:
		return "File Symlink"
	case TypeDirectorySymlink:
		return "Directory Symlink"
	case TypeJunction:
		return "Junction"
	case TypeOtherReparsePoint:
		return "Other Reparse Point"
	default:
		return "Unknown"
	}
}
