//go:build !darwin && !windows

package dialog

import "errors"

func pickFolder(string) (string, error) {
	return "", errors.New("системный выбор папки не поддерживается на этой ОС — введите путь вручную")
}

func pickFile(string) (string, error) {
	return "", errors.New("системный выбор файла не поддерживается на этой ОС — введите путь вручную")
}

func pickImage(string) (string, error) {
	return "", errors.New("системный выбор изображения не поддерживается на этой ОС — введите путь вручную")
}
