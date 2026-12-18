package workshop

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// FILE_CREATE returns a handle to a new directory and fails on any collision.
// Keep that handle exclusively through setup and any cleanup.
func createLink(target, link string) error {
	data, err := junctionData(target)
	if err != nil {
		return err
	}
	link = strings.TrimPrefix(filepath.Clean(link), `\\?\`)
	if !filepath.IsAbs(link) || len(filepath.VolumeName(link)) != 2 {
		return fmt.Errorf("junction requires a local DayZ directory: %s", link)
	}
	name, err := windows.NewNTUnicodeString(`\??\` + link)
	if err != nil {
		return err
	}
	attrs := windows.OBJECT_ATTRIBUTES{ObjectName: name, Attributes: windows.OBJ_CASE_INSENSITIVE}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	var h windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&h, windows.FILE_GENERIC_WRITE|windows.DELETE, &attrs, &status,
		nil, 0, 0, windows.FILE_CREATE, windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return fmt.Errorf("create junction directory %s: %w", link, err)
	}
	defer windows.CloseHandle(h)
	var returned uint32
	err = windows.DeviceIoControl(h, windows.FSCTL_SET_REPARSE_POINT, &data[0], uint32(len(data)), nil, 0, &returned, nil)
	if err != nil {
		disposition := [4]byte{1}
		if cleanup := windows.SetFileInformationByHandle(h, windows.FileDispositionInfo, &disposition[0], uint32(len(disposition))); cleanup != nil {
			return fmt.Errorf("junction setup failed: %w; inspect %s (cleanup failed: %v)", err, link, cleanup)
		}
		return fmt.Errorf("create directory junction (requires a writable NTFS game directory): %w", err)
	}
	return nil
}

func junctionData(target string) ([]byte, error) {
	target = strings.TrimPrefix(filepath.Clean(target), `\\?\`)
	if !filepath.IsAbs(target) || len(filepath.VolumeName(target)) != 2 || target[1] != ':' {
		return nil, fmt.Errorf("Workshop junction requires a local drive path: %s", target)
	}
	name, err := windows.UTF16FromString(`\??\` + target)
	if err != nil {
		return nil, err
	}
	// REPARSE_DATA_BUFFER: 8-byte header, 8-byte mount point fields,
	// then NUL-terminated substitute and display names. Offsets and lengths
	// are in bytes; lengths exclude the terminators.
	display := name[4:]
	size := 16 + 2*(len(name)+len(display))
	if size > windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE {
		return nil, fmt.Errorf("Workshop path too long for a junction")
	}
	buf := make([]byte, 16, size)
	le := binary.LittleEndian
	le.PutUint32(buf, windows.IO_REPARSE_TAG_MOUNT_POINT)
	le.PutUint16(buf[4:], uint16(size-8))
	le.PutUint16(buf[10:], uint16(2*(len(name)-1)))
	le.PutUint16(buf[12:], uint16(2*len(name)))
	le.PutUint16(buf[14:], uint16(2*(len(display)-1)))
	for _, s := range [][]uint16{name, display} {
		for _, c := range s {
			buf = le.AppendUint16(buf, c)
		}
	}
	return buf, nil
}
