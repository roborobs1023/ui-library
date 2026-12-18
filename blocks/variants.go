package blocks

// LoginVariant selects one official shadcn/ui login block. The value is the
// official block name.
type LoginVariant string

const (
	LoginSimple    LoginVariant = "login-01"
	LoginCover     LoginVariant = "login-02"
	LoginMuted     LoginVariant = "login-03"
	LoginSplit     LoginVariant = "login-04"
	LoginEmailOnly LoginVariant = "login-05"
)

// SignupVariant selects one official shadcn/ui signup block. The value is the
// official block name.
type SignupVariant string

const (
	SignupSimple SignupVariant = "signup-01"
	SignupCover  SignupVariant = "signup-02"
	SignupMuted  SignupVariant = "signup-03"
	SignupSplit  SignupVariant = "signup-04"
	SignupSocial SignupVariant = "signup-05"
)
