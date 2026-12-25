package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	libhlpciph "github.com/ElfAstAhe/go-service-template/pkg/helper/cipher"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/keys"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	libutlciph "github.com/ElfAstAhe/go-service-template/pkg/utils/cipher"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

func (tc *ToolsContainer) producerHashCipher() (any, error) {
	return libutlciph.NewSHA256Hash(), nil
}

func (tc *ToolsContainer) producerDataCipher() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	hashCipherInst, err := container.GetInstance[utils.Cipher](InstanceHashCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceHashCipher), err)
	}

	var dataCipherKey []byte
	dataCipherKey, err = hashCipherInst.Encrypt([]byte(confInst.App.CipherKey))
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: build correct data cipher key failed", err)
	}

	res, err := libutlciph.NewAesGcmCipher(dataCipherKey)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDataCipher), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (tc *ToolsContainer) producerDataEncodedCipher() (any, error) {
	cipherInst, err := container.GetInstance[utils.Cipher](InstanceDataCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataCipher), err)
	}

	res, err := libutlciph.NewHexEncoder(cipherInst)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDataEncodedCipher), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (tc *ToolsContainer) producerDataPrefixedCipher() (any, error) {
	dataCipherInst, err := container.GetInstance[utils.Cipher](InstanceDataCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataCipher), err)
	}

	res, err := libhlpciph.NewPrefixedCipher(dataCipherInst, libhlpciph.DefaultCipherPrefix)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDataPrefixedCipher), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (tc *ToolsContainer) producerDataPrefixedEncoder() (any, error) {
	dataEncoderInst, err := container.GetInstance[utils.EncodedCipher](InstanceDataEncodedCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataEncodedCipher), err)
	}

	res, err := libhlpciph.NewPrefixedEncoder(dataEncoderInst, libhlpciph.DefaultCipherPrefix)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDataPrefixedEncoder), err)
	}

	return res, nil
}

func (tc *ToolsContainer) producerKeysHelper() (any, error) {
	res, err := keys.NewRSAHelper(keys.RSAKey2048)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceKeysHelper), err)
	}

	return res, nil
}

func (tc *ToolsContainer) producerJWTExtractor() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	key, err := confInst.Auth.JWT.ResolveKey()
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: resolve JWT key failed", err)
	}
	if len(confInst.App.AcceptTokenIssuers) == 0 {
		return nil, errs.NewContainerError(tc.GetName(), "provider: accept JWT issuers is empty", nil)
	}

	res, err := jwt.NewExtractor(
		key,
		confInst.Auth.JWT.SigningMethod,
		config.AppGroupName,
		confInst.App.AcceptTokenIssuers[0],
		confInst.Auth.JWT.Leeway,
	)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s failed", InstanceJWTExtractor), err)
	}

	return res, nil
}

func (tc *ToolsContainer) producerHTTPExtractor() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceJWTExtractor), err)
	}

	return jwt.NewHTTPExtractor(jwtExtractorInst, jwt.DefaultHTTPTokenPrefix), nil
}

func (tc *ToolsContainer) producerGRPCExtractor() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceJWTExtractor), err)
	}

	return jwt.NewGRPCExtractor(jwtExtractorInst, jwt.DefaultGRPCTokenPrefix), nil
}
