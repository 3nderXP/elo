package replica

import (
	"archive/zip"
	"compress/flate"
	"io"
	"os"
)

const sampleSize = 64 << 10

// methodFor tries to compress a part of the file. Mods, textures, and worlds are already
// compressed, and trying again would only take time.
func methodFor(path string, size int64) (uint16, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	// The middle says more than the beginning, which is often a header.
	sample := io.NewSectionReader(file, max(0, size-sampleSize)/2, sampleSize)
	var compressed counter
	compressor, err := flate.NewWriter(&compressed, flate.BestSpeed)
	if err != nil {
		return 0, err
	}
	read, err := io.Copy(compressor, sample)
	if err != nil {
		return 0, err
	}
	if err := compressor.Close(); err != nil {
		return 0, err
	}
	if int64(compressed)*10 > read*9 {
		return zip.Store, nil
	}
	return zip.Deflate, nil
}

type counter int64

func (c *counter) Write(content []byte) (int, error) {
	*c += counter(len(content))
	return len(content), nil
}
