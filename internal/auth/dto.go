package auth

type LoginRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	RememberMe bool   `json:"remember_me"`
}

type LoginResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ID           string      `json:"user_id"`
	Email        string      `json:"email"`
	Role         string      `json:"role"`
	Data         DataAccount `json:"data"`
}
type DataAccount struct {
	Account any `json:"account"`
}

// type AdminProfile struct {
// 	IDAdmin string `json:"id_admin"`
// }

// type KurirProfile struct {
// 	IDKurir   string `json:"id_kurir"`
// 	NamaKurir string `json:"nama_kurir"`
// 	NoTelp    string `json:"no_telp"`
// }

// type PelangganProfile struct {
// 	IDPelanggan   string `json:"id_pelanggan"`
// 	NamaPelanggan string `json:"nama_pelanggan"`
// 	NoTelp        string `json:"no_telp"`
// 	Alamat        string `json:"alamat"`
// }
