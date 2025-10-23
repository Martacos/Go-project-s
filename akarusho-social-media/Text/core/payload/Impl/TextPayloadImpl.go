package impl

import (
	"errors"
	"regexp"
	"text/core/common"
	"text/core/payload"
	"text/query/api/repository"
)

type TextPayloadImpl struct {
	textRepository repository.TextRepository
}

func NewTextPayloadImpl(repo repository.TextRepository) payload.TextPayload {
	return &TextPayloadImpl{textRepository: repo}
}

func (p *TextPayloadImpl) RegexpTextCode(textCode string) error {
	regexpTextCode := `^[A-Z0-9]{10}$`
	pattern := regexp.MustCompile(regexpTextCode)
	if !pattern.MatchString(textCode) {
		return errors.New("text code must have exactly ten characters")
	}
	return nil
}

func (p *TextPayloadImpl) UpdatedException(textCode string) error {
	text, err := p.textRepository.FindByTextCode(textCode)
	if err != nil || text == nil {
		return errors.New("Text is not found")
	}
	return nil
}

func (p *TextPayloadImpl) GetCode() (string, error) {
	var code string
	lastText, err := p.textRepository.FindLastText()
	if err != nil {
		return "", err
	}
	if lastText == nil {
		code = "TX10000001"
	} else {
		code = lastText.TextCode
		code = common.GenerateTextCode(code)
	}
	return code, nil
}
