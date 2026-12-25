// Command build-ru finishes the Windows portable package prepared by build-ru.sh.
// Like Viva build it patches the linked PE, but missing resources are fatal here.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/tools/manifest"
	"github.com/vivaui/viva/tools/tarball"
	"github.com/vivaui/viva/tools/winpkg"
	"github.com/vivaui/viva/tools/winres"
	"motty/internal/datadir"
)

func main() {
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: build-ru WINDOWS_STAGING_DIR OUTPUT.zip")
		os.Exit(2)
	}
	if err := pack(flag.Arg(0), flag.Arg(1)); err != nil {
		fmt.Fprintln(os.Stderr, "build-ru:", err)
		os.Exit(1)
	}
}

func pack(dir, output string) error {
	m, err := manifest.Load(".")
	if err != nil {
		return err
	}
	if m.App.Name != "Terminal RU" || m.App.Executable != "motty" || m.App.Version != "0.5.8" ||
		m.App.Icon != "assets/icon.png" || m.Windows.Publisher != "Omnividente" {
		return fmt.Errorf("unexpected distribution metadata in viva.toml")
	}
	if _, err := os.Stat(filepath.Join(dir, datadir.PortableName, "README.txt")); err != nil {
		return err
	}
	ico, _, err := winpkg.LoadIcon(m.Path(m.App.Icon))
	if err != nil {
		return err
	}
	program := filepath.Join(dir, "motty.exe")
	exe, err := os.ReadFile(program)
	if err != nil {
		return err
	}
	patched, err := winres.Patch(exe, ico, winres.Info{
		Name: m.App.Name, Description: m.App.Name, Version: m.App.Version,
		Publisher: m.Windows.Publisher, File: "motty.exe",
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(program, patched, 0o755); err != nil {
		return err
	}
	file, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := writeZip(file, os.DirFS(dir), tarball.SourceDate()); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func writeZip(out io.Writer, tree fs.FS, stamp time.Time) error {
	archive := zip.NewWriter(out)
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected file type: %s", name)
		}
		header := zip.FileHeader{Name: name, Modified: stamp, Method: zip.Deflate}
		header.SetMode(0o644)
		if name == "motty.exe" {
			header.SetMode(0o755)
		}
		target, err := archive.CreateHeader(&header)
		if err != nil {
			return err
		}
		source, err := tree.Open(name)
		if err != nil {
			return err
		}
		defer source.Close()
		_, err = io.Copy(target, source)
		return err
	})
	if err != nil {
		return err
	}
	return archive.Close()
}
