package fileutil

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestIsExist(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestIsExist")

	cases := []string{"./", "./file.go", "./a.txt"}
	expected := []bool{true, true, false}

	for i := 0; i < len(cases); i++ {
		actual := IsExist(cases[i])
		assert.Equal(expected[i], actual)
	}
}

func TestCreateFile(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCreateFile")

	f := "./testdata/text.txt"
	if CreateFile(f) {
		file, err := os.Open(f)
		assert.IsNil(err)
		assert.Equal(f, file.Name())

		defer file.Close()
	} else {
		t.FailNow()
	}
	os.Remove(f)
}

func TestCreateDir(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCreateDir")

	pwd, err := os.Getwd()
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	dirPath := pwd + "/a/b"
	err = CreateDir(dirPath)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	assert.Equal(true, IsExist(dirPath))

	os.RemoveAll(pwd + "/a")

	assert.Equal(false, IsExist(dirPath))
}

func TestIsDir(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestIsDir")

	cases := []string{"./", "./a.txt"}
	expected := []bool{true, false}

	for i := 0; i < len(cases); i++ {
		actual := IsDir(cases[i])
		assert.Equal(expected[i], actual)
	}
}

func TestRemoveFile(t *testing.T) {
	t.Parallel()
	assert := internal.NewAssert(t, "TestRemoveFile")

	f := "./text.txt"
	CreateFile(f)
	err := RemoveFile(f)
	assert.IsNil(err)
}

func TestRemoveDir(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRemoveDir")

	err := os.MkdirAll("./tempdir/a/b", 0755)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	var deletedPaths []string

	err = RemoveDir("./tempdir", func(p string) {
		deletedPaths = append(deletedPaths, p)
	})
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	assert.Equal([]string{"./tempdir", "tempdir/a", "tempdir/a/b"}, deletedPaths)
	assert.Equal(false, IsExist("./tempdir"))
}

func TestCopyFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestCopyFile")

	srcFile := "./text.txt"
	CreateFile(srcFile)

	destFile := "./text_copy.txt"

	err := CopyFile(srcFile, destFile)
	if err != nil {
		file, err := os.Open(destFile)
		assert.IsNil(err)
		assert.Equal(destFile, file.Name())
	}
	os.Remove(srcFile)
	os.Remove(destFile)
}

func TestCopyFilePreservesSource(t *testing.T) {
	for _, mode := range []string{"same", "hardlink", "different"} {
		t.Run(mode, func(t *testing.T) {
			assert := internal.NewAssert(t, "TestCopyFilePreservesSource")
			src := filepath.Join(t.TempDir(), "source.txt")
			assert.IsNil(os.WriteFile(src, []byte("keep this content"), 0600))
			dst := src + ".copy"
			if mode == "same" {
				dst = src
			} else if mode == "hardlink" {
				if err := os.Link(src, dst); err != nil {
					t.Skipf("hard links unavailable: %v", err)
				}
			}
			err := CopyFile(src, dst)
			if (err != nil) != (mode != "different") {
				t.Errorf("unexpected copy result: %v", err)
			}
			data, err := os.ReadFile(src)
			assert.IsNil(err)
			assert.Equal("keep this content", string(data))
			data, err = os.ReadFile(dst)
			assert.IsNil(err)
			assert.Equal("keep this content", string(data))
		})
	}
}

func TestReadFileToString(t *testing.T) {
	assert := internal.NewAssert(t, "TestReadFileToString")

	path := "./text.txt"
	CreateFile(path)

	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0777)
	defer f.Close()

	_, err := f.WriteString("hello world")
	if err != nil {
		t.Error(err)
	}

	content, _ := ReadFileToString(path)
	assert.Equal("hello world", content)

	os.Remove(path)
}

func TestClearFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestClearFile")

	path := "./text.txt"
	CreateFile(path)

	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0777)
	defer f.Close()

	_, err := f.WriteString("hello world")
	if err != nil {
		t.Error(err)
	}

	err = ClearFile(path)
	assert.IsNil(err)

	content, _ := ReadFileToString(path)
	assert.Equal("", content)

	os.Remove(path)
}

func TestReadFileByLine(t *testing.T) {
	assert := internal.NewAssert(t, "TestReadFileByLine")

	path := "./text.txt"
	CreateFile(path)

	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0777)

	defer f.Close()

	_, err := f.WriteString("hello\nworld")
	if err != nil {
		t.Error(err)
	}

	expected := []string{"hello", "world"}
	actual, _ := ReadFileByLine(path)
	assert.Equal(expected, actual)

	os.Remove(path)
}

func TestZipAndUnZip(t *testing.T) {
	assert := internal.NewAssert(t, "TestZipAndUnZip")

	srcFile := "./text.txt"
	CreateFile(srcFile)

	file, _ := os.OpenFile(srcFile, os.O_WRONLY|os.O_TRUNC, 0777)
	defer file.Close()

	_, err := file.WriteString("hello\nworld")
	if err != nil {
		t.Fail()
	}

	zipFile := "./text.zip"
	err = Zip(srcFile, zipFile)
	assert.IsNil(err)

	unZipPath := "./unzip"
	err = UnZip(zipFile, unZipPath)
	assert.IsNil(err)

	unZipFile := "./unzip/text.txt"
	assert.Equal(true, IsExist(unZipFile))

	os.Remove(srcFile)
	os.Remove(zipFile)
	os.RemoveAll(unZipPath)
}

func TestWriteZipFileReportsFlushError(t *testing.T) {
	src := filepath.Join(t.TempDir(), "small.txt")
	if err := os.WriteFile(src, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	// A small entry stays in the ZIP writer's buffer until Close.
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	if err := writeZipFile(writer, src); err != io.ErrClosedPipe {
		t.Fatalf("got %v, want %v", err, io.ErrClosedPipe)
	}
	if err := writeZipFile(writer, src+".missing"); !os.IsNotExist(err) {
		t.Fatalf("expected the source error to take precedence, got %v", err)
	}
}

func TestZipReportsUnreadableFileInSubfolder(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a file the current user cannot read")
	}
	assert := internal.NewAssert(t, "TestZipReportsUnreadableFileInSubfolder")

	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	assert.IsNil(os.Mkdir(sub, 0755))
	secret := filepath.Join(sub, "secret.txt")
	assert.IsNil(os.WriteFile(secret, []byte("secret"), 0000))

	err := Zip(dir, filepath.Join(t.TempDir(), "out.zip"))
	assert.IsNotNil(err)
}

func TestZipKeepsEmptyFoldersAndFileModes(t *testing.T) {
	assert := internal.NewAssert(t, "TestZipKeepsEmptyFoldersAndFileModes")

	dir := filepath.Join(t.TempDir(), "app")
	assert.IsNil(os.MkdirAll(filepath.Join(dir, "bin"), 0755))
	assert.IsNil(os.MkdirAll(filepath.Join(dir, "data", "logs"), 0755))
	assert.IsNil(os.WriteFile(filepath.Join(dir, "bin", "run.sh"), []byte("#!/bin/sh"), 0700))
	assert.IsNil(os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("secret"), 0600))

	zipFile := filepath.Join(t.TempDir(), "app.zip")
	assert.IsNil(Zip(dir, zipFile))

	unZipPath := t.TempDir()
	assert.IsNil(UnZip(zipFile, unZipPath))

	assert.Equal(true, IsDir(filepath.Join(unZipPath, "data", "logs")))

	content, err := ReadFileToString(filepath.Join(unZipPath, "bin", "run.sh"))
	assert.IsNil(err)
	assert.Equal("#!/bin/sh", content)

	if runtime.GOOS != "windows" {
		mode, err := FileMode(filepath.Join(unZipPath, "bin", "run.sh"))
		assert.IsNil(err)
		assert.Equal(os.FileMode(0700), mode)

		mode, err = FileMode(filepath.Join(unZipPath, "secret.txt"))
		assert.IsNil(err)
		assert.Equal(os.FileMode(0600), mode)
	}
}

func TestZipSkipsEmptyFolderRejectedByUnZip(t *testing.T) {
	assert := internal.NewAssert(t, "TestZipSkipsEmptyFolderRejectedByUnZip")

	dir := filepath.Join(t.TempDir(), "app")
	assert.IsNil(os.MkdirAll(filepath.Join(dir, "..cache"), 0755))
	assert.IsNil(os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644))

	zipFile := filepath.Join(t.TempDir(), "app.zip")
	assert.IsNil(Zip(dir, zipFile))

	unZipPath := t.TempDir()
	assert.IsNil(UnZip(zipFile, unZipPath))
	assert.Equal(true, IsExist(filepath.Join(unZipPath, "a.txt")))
}

func TestZipAppendEntry(t *testing.T) {
	assert := internal.NewAssert(t, "TestZipAppendEntry")

	zipFile := "./text.zip"
	err := CopyFile("./testdata/file.go.zip", zipFile)
	assert.IsNil(err)

	srcFile := "./text.txt"
	CreateFile(srcFile)

	file, _ := os.OpenFile(srcFile, os.O_WRONLY|os.O_TRUNC, os.ModePerm)

	_, err = file.WriteString("hello\nworld")
	if err != nil {
		t.Fail()
	}
	file.Close()

	err = ZipAppendEntry(srcFile, zipFile)
	assert.IsNil(err)

	err = ZipAppendEntry("./testdata", zipFile)
	assert.IsNil(err)

	unZipPath := "./unzip"
	err = UnZip(zipFile, unZipPath)
	assert.IsNil(err)

	assert.Equal(true, IsExist("./unzip/text.txt"))
	assert.Equal(true, IsExist("./unzip/file.go"))
	assert.Equal(true, IsExist("./unzip/testdata/file.go.zip"))
	assert.Equal(true, IsExist("./unzip/testdata/test.txt"))

	os.Remove(srcFile)
	os.Remove(zipFile)
	os.RemoveAll(unZipPath)
}

func TestZipFolder(t *testing.T) {
	// assert := internal.NewAssert(t, "TestZipFolder")

	// toZipFolder := "./tempdir/a/b"
	// zipFolder := "./tempdir/a/b.zip"

	// err := Zip(toZipFolder, zipFolder)
	// assert.IsNil(err)
	// assert.Equal(true, IsExist(zipFolder))

	// os.Remove(zipFolder)
}

func TestFileMode(t *testing.T) {
	assert := internal.NewAssert(t, "TestFileMode")

	srcFile := "./text.txt"
	CreateFile(srcFile)

	mode, err := FileMode(srcFile)

	assert.IsNotNil(mode)
	assert.IsNil(err)

	os.Remove(srcFile)
}

func TestIsLink(t *testing.T) {
	assert := internal.NewAssert(t, "TestIsLink")

	srcFile := "./text.txt"
	CreateFile(srcFile)

	linkFile := "./text.link"
	if !IsExist(linkFile) {
		_ = os.Symlink(srcFile, linkFile)
	}
	assert.Equal(true, IsLink(linkFile))

	assert.Equal(false, IsLink("./file.go"))

	os.Remove(srcFile)
	os.Remove(linkFile)
}

func TestMiMeType(t *testing.T) {
	assert := internal.NewAssert(t, "TestMiMeType")

	f, _ := os.Open("./file.go")
	defer f.Close()
	assert.Equal("text/plain; charset=utf-8", MiMeType(f))
	assert.Equal("text/plain; charset=utf-8", MiMeType("./file.go"))
}

func TestListFileNames(t *testing.T) {
	assert := internal.NewAssert(t, "TestListFileNames")

	filesInPath, err := ListFileNames("../internal")
	assert.IsNil(err)

	expected := []string{"assert.go", "assert_test.go", "error_join.go"}
	assert.Equal(expected, filesInPath)
}

func TestCurrentPath(t *testing.T) {
	absPath := CurrentPath()
	t.Log(absPath)
}

func TestIsZipFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestIsZipFile")

	assert.Equal(false, IsZipFile("./file.go"))
	assert.Equal(true, IsZipFile("./testdata/file.go.zip"))
}

func TestIsZipFileEmptyArchive(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "empty.zip")
	if err := Zip(t.TempDir(), archive); err != nil {
		t.Fatal(err)
	}
	if !IsZipFile(archive) {
		t.Error("IsZipFile rejected the archive of an empty directory")
	}

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	if err := w.SetComment("empty archive"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if !IsZipFile(archive) {
		t.Error("IsZipFile rejected an empty archive with a comment")
	}

	data := buf.Bytes()
	nonempty := append([]byte(nil), data...)
	nonempty[10] = 1 // one entry claimed, but no central directory
	for name, invalid := range map[string][]byte{
		"signature alone":    data[:4],
		"missing comment":    data[:22],
		"trailing garbage":   append(data, 'x'),
		"inconsistent count": nonempty,
	} {
		if err := os.WriteFile(archive, invalid, 0600); err != nil {
			t.Fatal(err)
		}
		if IsZipFile(archive) {
			t.Errorf("IsZipFile accepted %s", name)
		}
	}
}

func TestFileSize(t *testing.T) {
	assert := internal.NewAssert(t, "TestFileSize")

	size, err := FileSize("./testdata/test.txt")

	assert.IsNil(err)
	assert.Equal(int64(20), size)
}

func TestMTime(t *testing.T) {
	assert := internal.NewAssert(t, "TestMTime")

	mtime, err := MTime("./testdata/test.txt")
	t.Log("TestMTime", mtime)
	assert.IsNil(err)
	// assert.Equal(int64(1682478195), mtime)
}

func TestSha(t *testing.T) {
	assert := internal.NewAssert(t, "TestSha")

	sha1, err := Sha("./testdata/test.txt", 1)
	assert.IsNil(err)

	sha256, err := Sha("./testdata/test.txt", 256)
	assert.IsNil(err)

	sha512, err := Sha("./testdata/test.txt", 512)
	assert.IsNil(err)

	assert.Equal("dda3cf10c5a6ff6c6659a497bf7261b287af2bc7", sha1)
	assert.Equal("aa6d0a3fbc3442c228d606da09e0c1dc98c69a1cac3da1909199e0266171df35", sha256)
	assert.Equal("d22aba2a1b7a2e2f512756255cc1c3708905646920cb1eb95e45b531ba74774dbbb89baebf1f716220eb9cf4908f1cfc5b2a01267704d9a59f59d77cab609870", sha512)
}

func TestReadCsvFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestReadCsvFile")

	content, err := ReadCsvFile("./testdata/demo.csv")

	assert.IsNil(err)

	assert.Equal(3, len(content))
	assert.Equal(3, len(content[0]))
	assert.Equal("Bob", content[0][0])
}

func TestWriteCsvFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteCsvFile")

	csvFilePath := "./testdata/test1.csv"
	content := [][]string{
		{"Lili", "22", "female"},
		{"Jim", "21", "male"},
	}

	err := WriteCsvFile(csvFilePath, content, false)
	assert.IsNil(err)

	readContent, err := ReadCsvFile(csvFilePath)

	assert.IsNil(err)

	assert.Equal(2, len(readContent))
	assert.Equal(3, len(readContent[0]))
	assert.Equal("Lili", readContent[0][0])

	// RemoveFile(csvFilePath)
}

func TestWriteCsvFileRoundTrip(t *testing.T) {
	for _, delimiter := range []rune{',', ';'} {
		t.Run(string(delimiter), func(t *testing.T) {
			assert := internal.NewAssert(t, "TestWriteCsvFileRoundTrip")
			path := filepath.Join(t.TempDir(), "quoted.csv")
			want := [][]string{{"a,b;c", "\"quoted\"", "two\nlines"}}
			records := [][]string{append([]string(nil), want[0]...)}
			assert.IsNil(WriteCsvFile(path, records, false, delimiter))
			got, err := ReadCsvFile(path, delimiter)
			assert.IsNil(err)
			assert.Equal(want, got)
			assert.Equal(want, records)
		})
	}
}

func TestWriteCsvFileOverwriteAndAppend(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteCsvFileOverwriteAndAppend")
	path := filepath.Join(t.TempDir(), "overwrite.csv")
	assert.IsNil(os.WriteFile(path, []byte(strings.Repeat("old,value\n", 10)), 0600))
	assert.IsNil(WriteCsvFile(path, [][]string{{"new", "row"}}, false))
	got, err := ReadCsvFile(path)
	assert.IsNil(err)
	assert.Equal([][]string{{"new", "row"}}, got)
	assert.IsNil(WriteCsvFile(path, [][]string{{"appended", "row"}}, true))
	got, err = ReadCsvFile(path)
	assert.IsNil(err)
	assert.Equal([][]string{{"new", "row"}, {"appended", "row"}}, got)
}

func TestWriteMapsToCsv(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteMapsToCSV")

	csvFilePath := "./testdata/test4.csv"
	records := []map[string]any{
		{"Name": "Lili", "Age": "22", "Gender": "female"},
		{"Name": "Jim", "Age": "21", "Gender": "male"},
	}

	headers := []string{"Name", "Age", "Gender"}
	err := WriteMapsToCsv(csvFilePath, records, false, ';', headers)

	assert.IsNil(err)

	content, err := ReadCsvFile(csvFilePath, ';')

	assert.IsNil(err)

	assert.Equal(3, len(content))
	assert.Equal(3, len(content[0]))
	assert.Equal("Lili", content[1][0])
	assert.Equal("22", content[1][1])
	assert.Equal("female", content[1][2])
}

func TestWriteMapsToCsvEmptyRecords(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteMapsToCsvEmptyRecords")
	path := filepath.Join(t.TempDir(), "empty.csv")

	assert.IsNil(WriteMapsToCsv(path, nil, false, ','))
	content, err := os.ReadFile(path)
	assert.IsNil(err)
	assert.Equal("", string(content))

	assert.IsNil(WriteMapsToCsv(path, nil, false, ',', []string{"Name", "Age"}))
	content, err = os.ReadFile(path)
	assert.IsNil(err)
	assert.Equal("Name,Age\n", string(content))

	assert.IsNil(WriteMapsToCsv(path, []map[string]any{}, true, ','))
	content, err = os.ReadFile(path)
	assert.IsNil(err)
	assert.Equal("Name,Age\n", string(content))

	assert.IsNil(WriteMapsToCsv(path, []map[string]any{}, false, ','))
	content, err = os.ReadFile(path)
	assert.IsNil(err)
	assert.Equal("", string(content))
}

func TestWriteStringToFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteStringToFile")

	filepath := "./test.txt"

	file, err := os.Create(filepath)
	if err != nil {
		t.Fail()
	}

	err = WriteStringToFile(filepath, "hello world", false)
	if err != nil {
		t.Fail()
	}

	content1, err := ReadFileToString(filepath)
	if err != nil {
		t.Fail()
	}

	err = WriteStringToFile(filepath, "hello", false)
	if err != nil {
		t.Fail()
	}

	content2, err := ReadFileToString(filepath)
	if err != nil {
		t.Fail()
	}

	err = WriteStringToFile(filepath, " world", true)
	if err != nil {
		t.Fail()
	}

	content3, err := os.ReadFile(filepath)
	if err != nil {
		t.Fail()
	}

	assert.Equal("hello world", content1)
	assert.Equal("hello", content2)
	assert.Equal("hello world", string(content3))

	_ = file.Close()
	_ = os.Remove(filepath)
}

func TestWriteBytesToFile(t *testing.T) {
	assert := internal.NewAssert(t, "TestWriteBytesToFile")

	filepath := "./bytes.txt"

	file, err := os.Create(filepath)
	if err != nil {
		t.Fail()
	}

	defer file.Close()

	err = WriteBytesToFile(filepath, []byte("hello"))
	if err != nil {
		t.Fail()
	}

	content, err := os.ReadFile(filepath)
	if err != nil {
		t.Fail()
	}

	assert.Equal("hello", string(content))

	os.Remove(filepath)
}

func TestReadFile(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nDisallow: /deny\n")
	}))
	defer ts.Close()

	reader, close, err := ReadFile(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer close()

	dat, err := io.ReadAll(reader)
	if err != nil {
		t.Fail()
	}

	want := `User-agent: *
Disallow: /deny
`
	internal.NewAssert(t, "TestReadFile").Equal(want, string(dat))
}

func TestReadFileHTTPErrorStatus(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusInternalServerError} {
		code := code
		t.Run(fmt.Sprintf("status_%d", code), func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "error page body", code)
			}))
			defer ts.Close()

			reader, closeFn, err := ReadFile(ts.URL)
			if closeFn == nil {
				t.Fatal("closeFn must never be nil")
			}
			defer closeFn()

			if err == nil {
				t.Fatalf("expected an error for HTTP %d, got nil", code)
			}
			if reader != nil {
				t.Fatalf("expected a nil reader for HTTP %d", code)
			}
			if !strings.Contains(err.Error(), fmt.Sprint(code)) {
				t.Fatalf("expected error to mention status %d, got %q", code, err.Error())
			}
		})
	}
}

func TestReadlineFile(t *testing.T) {
	path := "./testdata/demo.csv"
	reader, err := NewFileReader(path)
	if err != nil {
		t.Fail()
	}
	defer reader.Close()

	indexMap := make(map[string]int64)
	defer reader.Close()
	for {
		offset := reader.Offset()
		line, err := reader.ReadLine()
		if err == io.EOF {
			break
		}
		indexMap[line] = offset
	}

	lines, err := ReadFileByLine(path)
	if err != nil {
		t.Fail()
	}
	for _, line := range lines {
		offset, ok := indexMap[line]
		if !ok {
			t.Fail()
		}
		if err = reader.SeekOffset(offset); err != nil {
			t.Fail()
		}
		lineRead, err := reader.ReadLine()
		if err == io.EOF {
			break
		}
		internal.NewAssert(t, "TestReadlineFile").Equal(line, lineRead)
	}
}

func TestCopyDir(t *testing.T) {
	assert := internal.NewAssert(t, "TestCopyDir")

	src := "./testdata"
	dest := "./testdata_copy"

	err := CopyDir(src, dest)
	assert.IsNil(err)

	assert.Equal(true, IsExist(dest))

	filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		destPath := strings.Replace(path, src, dest, 1)
		assert.Equal(true, IsExist(destPath))
		return nil
	})

	os.RemoveAll(dest)
}

func TestParallelChunkRead(t *testing.T) {
	assert := internal.NewAssert(t, "TestParallelChunkRead")

	const mb = 1024 * 1024
	const defaultChunkSizeMB = 100 // 默认值

	numParsers := runtime.NumCPU()

	linesCh := make(chan []string, numParsers)
	filePath := "./testdata/test1.csv" // 替换为你的文件路径

	go ParallelChunkRead(filePath, linesCh, defaultChunkSizeMB, numParsers)

	var totalLines int
	for lines := range linesCh {
		totalLines += len(lines)

		assert.Equal("Lili,22,female", lines[0])
		assert.Equal("Jim,21,male", lines[1])
	}

	assert.Equal(2, totalLines)
}

func TestParallelChunkReadPreservesCompleteLines(t *testing.T) {
	const chunkSize = 1024 * 1024
	for _, firstLineLength := range []int{chunkSize - 2, chunkSize - 1} {
		want := []string{
			strings.Repeat("a", firstLineLength),
			"é split across a chunk boundary",
			strings.Repeat("b", 2*chunkSize+19),
			"",
			"last line without newline",
		}
		path := filepath.Join(t.TempDir(), "large.txt")
		if err := os.WriteFile(path, []byte(strings.Join(want, "\n")), 0600); err != nil {
			t.Fatal(err)
		}
		for _, workers := range []int{1, 4} {
			t.Run(fmt.Sprintf("firstLine=%d/workers=%d", firstLineLength, workers), func(t *testing.T) {
				linesCh := make(chan []string, workers)
				errCh := make(chan error, 1)
				go func() { errCh <- ParallelChunkRead(path, linesCh, 1, workers) }()
				counts := make(map[string]int)
				total := 0
				for lines := range linesCh {
					for _, line := range lines {
						counts[line]++
						total++
					}
				}
				if err := <-errCh; err != nil {
					t.Fatal(err)
				}
				if total != len(want) {
					t.Errorf("read %d lines, want %d", total, len(want))
				}
				for _, line := range want {
					if counts[line] != 1 {
						t.Errorf("line with %d bytes appeared %d times, want 1", len(line), counts[line])
					}
				}
			})
		}
	}
}

<<<<<<< HEAD
func TestParallelChunkReadErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte("line\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		path        string
		chunkSizeMB int
		workers     int
	}{
		{"missing file", filepath.Join(dir, "missing"), 1, 2},
		{"directory", dir, 1, 2},
		{"negative chunk size", path, -1, 2},
		{"chunk size overflow", path, math.MaxInt/(1024*1024) + 1, 2},
		{"negative workers", path, 1, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := make(chan []string, 1)
			result := make(chan error, 1)
			go func() { result <- ParallelChunkRead(tc.path, lines, tc.chunkSizeMB, tc.workers) }()
			select {
			case err := <-result:
				if err == nil {
					t.Error("expected an error")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("ParallelChunkRead did not return")
			}
			select {
			case _, ok := <-lines:
				if ok {
					t.Error("unexpected lines on failure")
				}
			default:
				t.Error("channel still open after ParallelChunkRead returned")
			}
		})
	}

	if err := ParallelChunkRead(dir, nil, 1, 1); err == nil {
		t.Error("expected an error for a nil output channel")
	}
}

type failingChunkReader struct{}

func (failingChunkReader) ReadAt(p []byte, off int64) (int, error) {
	if off == 0 {
		return copy(p, "a\n"), nil
	}
	return 0, io.ErrUnexpectedEOF
}

func TestReadChunksWorkerError(t *testing.T) {
	// The first worker has a complete line but no receiver. A later read
	// failure must unblock both that send and the offset producer.
	lines := make(chan []string)
	result := make(chan error, 1)
	go func() { result <- readChunks(failingChunkReader{}, 64, lines, 2, 4) }()
	select {
	case err := <-result:
		if err != io.ErrUnexpectedEOF {
			t.Errorf("expected the worker's read error, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("readChunks did not stop after a worker error")
	}
}

=======
>>>>>>> main
func TestChunkRead(t *testing.T) {
	assert := internal.NewAssert(t, "TestChunkRead")

	const mb = 1024 * 1024
	const defaultChunkSizeMB = 100 // 默认值

	filePath := "./testdata/test1.csv" // 替换为你的文件路径
	f, err := os.Open(filePath)
	if err != nil {
		return
	}

	defer f.Close()

	var bufPool = sync.Pool{
		New: func() interface{} {
			return make([]byte, 0, defaultChunkSizeMB*mb)
		},
	}

	lines, err := ChunkRead(f, 0, 100, &bufPool)

	assert.Equal("Lili,22,female", lines[0])
	assert.Equal("Jim,21,male", lines[1])

}
