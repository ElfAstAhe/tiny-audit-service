package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

func (tc *ToolsContainer) providerHashCipher() (any, error) {
	return utils.NewSHA256Hash(), nil
}

func (tc *ToolsContainer) providerDataCipher() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}
	hashCipherInst, err := container.GetInstance[utils.Cipher](InstanceHashCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}

	var dataCipherKey []byte
	dataCipherKey, err = hashCipherInst.Encrypt([]byte(confInst.App.CipherKey))
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: build correct data cipher key", err)
	}

	res, err := utils.NewAesGcmCipher(dataCipherKey)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceDataCipher), err)
	}

	return res, nil
}

func (tc *ToolsContainer) providerDataCipherHelper() (any, error) {
	dataCipherInst, err := container.GetInstance[utils.Cipher](InstanceDataCipher)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}

	return helper.NewCipherHelper(dataCipherInst), nil
}

func (tc *ToolsContainer) providerKeysHelper() (any, error) {
	return helper.NewRSAKeysHelper(helper.RSAKey2048), nil
}

func (tc *ToolsContainer) providerJWTExtractorHelper() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}
	if !confInst.Auth.JWT.Enabled {
		return nil, errs.NewContainerError(tc.GetName(), "provider: JWT configuration not enabled", nil)
	}
	key, err := confInst.Auth.JWT.ResolveKey()
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: resolve JWT verify key failed", err)
	}
	if len(confInst.App.AcceptTokenIssuers) == 0 {
		return nil, errs.NewContainerError(tc.GetName(), "provider: accept token issuers list is empty", nil)
	}

	res, err := jwt.NewExtractor(
		key,
		confInst.Auth.JWT.SigningMethod,
		config.AppGroupName,
		confInst.App.AcceptTokenIssuers[0],
		confInst.Auth.JWT.Leeway,
	)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceJWTExtractorHelper), err)
	}

	return res, nil
}

func (tc *ToolsContainer) providerJWTExtractorHTTPHelper() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractorHelper)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}

	return jwt.NewHTTPExtractor(jwtExtractorInst, jwt.DefaultHTTPTokenPrefix), nil
}

func (tc *ToolsContainer) providerJWTExtractorGRPCHelper() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractorHelper)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}

	return jwt.NewGRPCExtractor(jwtExtractorInst, jwt.DefaultGRPCTokenPrefix), nil
}

func (tc *ToolsContainer) providerJWTAuthenticator() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractorHelper)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: retrieve instance failed", err)
	}
	res, err := auth.NewJWTAuthenticator(jwtExtractorInst)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceJWTAuthenticator), err)
	}

	return res, nil
}
