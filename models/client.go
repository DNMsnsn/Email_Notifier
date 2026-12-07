package models

import "time"

// Client est une fiche client (table "clients" existante).
// Copie fidèle du modèle de l'application de gestion : AutoMigrate n'est
// JAMAIS appelé par ce programme, la base n'est donc pas modifiée.
// Les dates sont des chaînes ISO "AAAA-MM-JJ".
type Client struct {
	ID int64 `gorm:"primaryKey" json:"id"`

	// Informations générales
	Entreprise string `gorm:"not null" json:"entreprise"`
	Adresse1   string `gorm:"column:adresse_1" json:"adresse_1"`
	Adresse2   string `gorm:"column:adresse_2;not null;default:''" json:"adresse_2"`
	Tel1       string `gorm:"column:tel_1" json:"tel_1"`
	Tel2       string `gorm:"column:tel_2;not null;default:''" json:"tel_2"`
	Mail1      string `gorm:"column:mail_1" json:"mail_1"`
	Mail2      string `gorm:"column:mail_2;not null;default:''" json:"mail_2"`
	Mail3      string `gorm:"column:mail_3;not null;default:''" json:"mail_3"`
	Pcharger   string `json:"pcharger"`

	// Informations techniques
	DNS       string `gorm:"column:dns" json:"dns"`
	DNSDtBuy  string `gorm:"column:dns_dt_buy" json:"dns_dt_buy"`
	DNSDtExp  string `gorm:"column:dns_dt_exp" json:"dns_dt_exp"` // échéance de paiement
	Paid      bool   `gorm:"not null;default:false" json:"paid"`
	SrvDtBuy  string `gorm:"column:srv_dt_buy" json:"srv_dt_buy"`
	Plan      string `json:"plan"`
	Host      string `json:"host"`
	CpanelUnm string `gorm:"column:cpanel_unm" json:"cpanel_unm"`
	CpanelPsw string `gorm:"column:cpanel_psw" json:"cpanel_psw"`
	WpUnm     string `gorm:"column:wp_unm" json:"wp_unm"`
	WpPsw     string `gorm:"column:wp_psw" json:"wp_psw"`

	// Ingénieur
	EngNm   string `gorm:"column:eng_nm" json:"eng_nm"`
	EngTel  string `gorm:"column:eng_tel" json:"eng_tel"`
	EngMail string `gorm:"column:eng_mail" json:"eng_mail"`

	// Notifications ("fait" ou "pas encore") et observation
	Not1   string `gorm:"not null" json:"not1"`
	Not2   string `gorm:"not null" json:"not2"`
	Not3   string `gorm:"not null" json:"not3"`
	Observ string `json:"observ"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
