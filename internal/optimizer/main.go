package optimizer

import (
	"io/fs"
	"path/filepath"
	"slices"
)

func (o *Optimizer) readDir(path string) (int, []string, error) {
	var count int
	var files []string

	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			ext := filepath.Ext(path)
			if slices.Contains(o.AvailableExtensions, ext) {
				count++
				files = append(files, path)
			}

		}

		return nil
	})

	if err != nil {
		return 0, nil, err
	}

	return count, files, nil
}

func (o *Optimizer) InitDefaultAvailableExtensions() {
	o.AvailableExtensions = []string{".png", ".jpg", ".jpeg"}
}

func (o *Optimizer) Run() error {
	count, files, err := o.readDir(o.Config.Dir)

	if err != nil {
		return err
	}

	var maxProcessed int = o.Config.MaxPeerToken * len(o.Config.Tokens)

	if count/(maxProcessed) > 1 {
		return &optimizeError{
			MaxOfProcessed: maxProcessed,
			NumberOfFiles:  count,
		}
	}

	o.fileSpeedUp(files)
	return nil
}
