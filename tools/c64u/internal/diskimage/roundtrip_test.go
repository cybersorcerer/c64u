package diskimage_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/diskimage"
)

// A 35-track disk has 664 blocks outside track 18, each holding 254 bytes.
const diskCapacity = 664 * 254

// pattern returns n bytes that differ from sector to sector, so that a
// swapped or repeated sector shows up in a comparison.
func pattern(n, seed int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + i/254 + seed)
	}
	return b
}

func newDisk(t *testing.T, tracks int) *diskimage.D64 {
	t.Helper()
	d, err := diskimage.NewD64("TESTDISK", "01", tracks)
	if err != nil {
		t.Fatalf("NewD64: %v", err)
	}
	return d
}

func addFile(t *testing.T, d *diskimage.D64, name string, content []byte) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return d.AddFile(path, name, diskimage.FileTypePRG)
}

func mustAddFile(t *testing.T, d *diskimage.D64, name string, content []byte) {
	t.Helper()
	if err := addFile(t, d, name, content); err != nil {
		t.Fatalf("AddFile %s: %v", name, err)
	}
}

func imageBytes(t *testing.T, d *diskimage.D64) []byte {
	t.Helper()
	data, err := d.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	return data
}

func checkContent(t *testing.T, image []byte, name string, want []byte) {
	t.Helper()
	got, err := diskimage.ExtractPRG(image, name)
	if err != nil {
		t.Errorf("ExtractPRG %s: %v", name, err)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s: read back %d bytes that differ from the %d written", name, len(got), len(want))
	}
}

func readDirectory(t *testing.T, image []byte) ([]diskimage.DirEntry, string) {
	t.Helper()
	entries, name, _, err := diskimage.ReadD64Directory(image)
	if err != nil {
		t.Fatalf("ReadD64Directory: %v", err)
	}
	return entries, name
}

func TestAddFile_ContentSurvives(t *testing.T) {
	for _, size := range []int{0, 1, 253, 254, 255, 256, 508, 509, 40000, diskCapacity} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			d := newDisk(t, 35)
			want := pattern(size, 0)
			mustAddFile(t, d, "FILE", want)
			checkContent(t, imageBytes(t, d), "FILE", want)
		})
	}
}

// The second byte of the last sector is the position of the last used byte,
// not a count: one data byte sits at position 2, a full sector ends at 255.
func TestAddFile_LastSectorLink(t *testing.T) {
	for size, want := range map[int]byte{1: 0x02, 253: 0xFE, 254: 0xFF} {
		d := newDisk(t, 35)
		mustAddFile(t, d, "FILE", pattern(size, 0))
		image := imageBytes(t, d)
		dir := 17*21*256 + 256 // 18/1
		track, sector := int(image[dir+3]), int(image[dir+4])
		off := (track-1)*21*256 + sector*256 // all tracks below 18 have 21 sectors
		if image[off] != 0 || image[off+1] != want {
			t.Errorf("%d bytes: link %02x %02x, want 00 %02x", size, image[off], image[off+1], want)
		}
	}
}

func TestAddFile_BlockCount(t *testing.T) {
	for size, want := range map[int]int{0: 1, 254: 1, 255: 2, 508: 2, 40000: 158} {
		d := newDisk(t, 35)
		mustAddFile(t, d, "FILE", pattern(size, 0))
		entries, _ := readDirectory(t, imageBytes(t, d))
		if len(entries) != 1 || entries[0].Blocks != want {
			t.Errorf("%d bytes: directory %+v, want one entry of %d blocks", size, entries, want)
		}
	}
}

func TestAddFile_UsesTheWholeDisk(t *testing.T) {
	d := newDisk(t, 35)
	const files = 4
	for i := 0; i < files; i++ {
		mustAddFile(t, d, fmt.Sprintf("F%d", i), pattern(diskCapacity/files, i))
	}
	image := imageBytes(t, d)
	for i := 0; i < files; i++ {
		checkContent(t, image, fmt.Sprintf("F%d", i), pattern(diskCapacity/files, i))
	}
}

func TestAddFile_DiskFull(t *testing.T) {
	d := newDisk(t, 35)
	if err := addFile(t, d, "FILE", pattern(diskCapacity+1, 0)); err == nil {
		t.Error("a file larger than the disk was accepted")
	}
}

// The BAM has no room for tracks 36-40: their entries would lie on the disk
// name, so files must stay on the first 35 tracks.
func TestAddFile_40TracksKeepDiskName(t *testing.T) {
	d := newDisk(t, 40)
	want := pattern(diskCapacity, 0)
	mustAddFile(t, d, "FILE", want)
	if err := addFile(t, d, "MORE", []byte{1}); err == nil {
		t.Error("a file was placed beyond track 35")
	}
	image := imageBytes(t, d)
	if _, name := readDirectory(t, image); name != "TESTDISK" {
		t.Errorf("disk name %q, want TESTDISK", name)
	}
	checkContent(t, image, "FILE", want)
}

// Four blocks each push the files past track 18, so a directory write that
// runs over the end of 18/18 damages one of them.
func TestAddFile_FullDirectory(t *testing.T) {
	d := newDisk(t, 35)
	for i := 0; i < diskimage.MaxDirEntries; i++ {
		mustAddFile(t, d, fmt.Sprintf("F%d", i), pattern(4*254, i))
	}
	if err := addFile(t, d, "MORE", []byte{1}); err == nil {
		t.Error("a file beyond the directory limit was accepted")
	}
	image := imageBytes(t, d)
	entries, _ := readDirectory(t, image)
	if len(entries) != diskimage.MaxDirEntries {
		t.Errorf("directory lists %d files, want %d", len(entries), diskimage.MaxDirEntries)
	}
	for i := 0; i < diskimage.MaxDirEntries; i++ {
		checkContent(t, image, fmt.Sprintf("F%d", i), pattern(4*254, i))
	}
}

// Written by hand, so the reader is checked without relying on the writer.
func TestReadD64Directory_EightEntriesPerSector(t *testing.T) {
	image := imageBytes(t, newDisk(t, 35))
	dir := image[17*21*256+256:] // 18/1
	for i := 0; i < 8; i++ {
		entry := dir[2+i*32:]
		entry[0], entry[1], entry[2] = 0x82, 17, byte(i)
		copy(entry[3:19], bytes.Repeat([]byte{0xA0}, 16))
		entry[3] = byte('A' + i)
		off := 16*21*256 + i*256 // 17/i
		copy(image[off:], []byte{0, 2, byte(i)})
	}
	entries, _ := readDirectory(t, image)
	if len(entries) != 8 {
		t.Errorf("directory lists %d files, want 8", len(entries))
	}
	checkContent(t, image, "H", []byte{7})
}
