package model

func CloneData(backPath, fileName string) error {
	_, err := DB.Exec("CLONE LOCAL DATA DIRECTORY = '" + backPath + "/" + fileName + "'")
	if err != nil {
		return err
	}
	return nil
}
