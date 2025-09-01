package entity

type Login struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Platform string `json:"platform"`
}

type LoginResponse struct {
	UserID       string  `json:"user_id"`
	UserName     string  `json:"user_name"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	Session      Session `json:"session"`
}

type CheckPermission struct {
	UserID   string `json:"user_id"`
	PermName string `json:"perm_name"`
	RoleID   string `json:"role_id"`
}
