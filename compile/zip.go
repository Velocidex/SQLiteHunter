package compile

import (
	"archive/zip"
	"encoding/json"
	"os"
)

func (self *Artifact) WriteZip(path string) (err error) {
	out_fd, err := os.OpenFile(path,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out_fd.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	w := zip.NewWriter(out_fd)
	defer func() {
		if cerr := w.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	artifact, err := self.Yaml()
	if err != nil {
		return err
	}

	f, err := w.Create("SQLiteHunter.yaml")
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(artifact))
	if err != nil {
		return err
	}

	serialized, err := json.MarshalIndent(self.Spec, " ", " ")
	if err != nil {
		return err
	}

	f, err = w.Create("spec.json")
	if err != nil {
		return err
	}
	_, err = f.Write(serialized)
	if err != nil {
		return err
	}

	f, err = w.Create("definitions.json")
	if err != nil {
		return err
	}
	_, err = f.Write(self.BuildIndex())
	if err != nil {
		return err
	}

	return nil
}
