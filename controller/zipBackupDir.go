package controller

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

func ZipBackupDir(saveBackupDataPath, backupDirName string) error {
	err := os.Chdir(saveBackupDataPath)
	if err != nil {
		log.Printf("切换目录失败，错误：: %v\n", err)
		return err
	}
	zipFile, err := os.Create(backupDirName + ".zip")
	if err != nil {
		log.Printf("创建压缩文件：%s.zip失败，错误: %v\n", backupDirName, err)
		return err
	}
	defer zipFile.Close()

	// 创建ZIP写入器
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// 遍历源目录
	err = filepath.Walk(backupDirName, func(filePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录本身（只处理文件）
		if fileInfo.IsDir() {
			return nil
		}

		// 创建ZIP文件中的文件头
		relPath, err := filepath.Rel(backupDirName, filePath)
		if err != nil {
			return fmt.Errorf("获取相对路径失败: %v", err)
		}

		// 确保路径使用正斜杠（ZIP标准）
		zipPath := filepath.ToSlash(relPath)

		// 创建文件头
		header, err := zip.FileInfoHeader(fileInfo)
		if err != nil {
			return fmt.Errorf("创建文件头失败: %v", err)
		}
		header.Name = zipPath
		header.Method = zip.Deflate // 使用DEFLATE压缩算法

		// 在ZIP中创建文件
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("创建ZIP条目失败: %v", err)
		}

		// 打开源文件
		file, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("打开源文件失败: %v", err)
		}
		defer file.Close()

		// 将文件内容复制到ZIP中
		n, err := io.Copy(writer, file)
		if err != nil {
			return fmt.Errorf("写入ZIP内容失败: %v", err)
		}
		// 输出压缩的内容
		log.Printf("成功压缩文件： %s/%s, 共写入了 %d 个字符的数据\n", backupDirName, fileInfo.Name(), n)
		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历目录失败: %v", err)
	}

	return nil
}
