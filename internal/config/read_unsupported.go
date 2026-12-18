//go:build !darwin || ios

package config

import "errors"

func readConfigPath(string) ([]byte, error) {
	return nil, errors.New("config_platform_unsupported")
}

func (*stylesheetReadBudget) readableUTF8Stylesheet(string) bool { return false }

func ReadQualifiedChapter(string) ([]byte, error) {
	return nil, errors.New("pdf_chapter_platform_unsupported")
}
