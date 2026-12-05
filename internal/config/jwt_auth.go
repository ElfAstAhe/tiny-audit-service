package config

const (
	FlagJWTAuthMasterPasswordSalt string = "%s-jwt-auth-master-password-salt" // CLI-флаг соли для хэширования паролей пользователей
)

const (
	KeyJWTAuthMasterPasswordSalt string = "%s.master_password_salt"
)

type JWTAuthConfig struct {
	*libconf.JWTAuthConfig
	// MasterPasswordSalt кастомная соль для хэширования паролей пользователей (Argon2/Bcrypt)
	MasterPasswordSalt string `mapstructure:"master_password_salt" json:"master_password_salt,omitempty" yaml:"master_password_salt,omitempty" toml:"master_password_salt,omitempty"`
}

func NewJWTAuthConfig(
    base *libconf.JWTAuthConfig,
    masterPasswordSalt string,
) *JWTAuthConfig {
    return &JWTAuthConfig{
        JWTAuthConfig: base,
        MasterPasswordSalt: masterPasswordSalt,
    }
}

func NewDefaultJWTAuthConfig() *JWTAuthConfig {
    return ...
}

func (jac *JWTAuthConfig) Validate() error {

}