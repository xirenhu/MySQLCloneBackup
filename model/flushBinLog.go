package model

func FlushBinLog() error {
	_, err := DB.Exec("FLUSH LOGS")
	return err
}
