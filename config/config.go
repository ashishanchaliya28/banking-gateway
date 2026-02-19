package config

import "github.com/spf13/viper"

type Config struct {
	Port                   string
	RedisURL               string
	JWTPublicKey           string
	ServiceName            string
	LogLevel               string
	AuthServiceURL         string
	AccountsServiceURL     string
	PaymentsServiceURL     string
	UPIServiceURL          string
	DepositsServiceURL     string
	LoansServiceURL        string
	WealthServiceURL       string
	RewardsServiceURL      string
	ProfileServiceURL      string
	NotificationServiceURL string
	RMServiceURL           string
	AnalyticsServiceURL    string
}

func Load() *Config {
	viper.AutomaticEnv()
	viper.SetDefault("PORT", "8080")
	return &Config{
		Port:                   viper.GetString("PORT"),
		RedisURL:               viper.GetString("REDIS_URL"),
		JWTPublicKey:           viper.GetString("JWT_PUBLIC_KEY"),
		ServiceName:            viper.GetString("SERVICE_NAME"),
		LogLevel:               viper.GetString("LOG_LEVEL"),
		AuthServiceURL:         viper.GetString("AUTH_SERVICE_URL"),
		AccountsServiceURL:     viper.GetString("ACCOUNTS_SERVICE_URL"),
		PaymentsServiceURL:     viper.GetString("PAYMENTS_SERVICE_URL"),
		UPIServiceURL:          viper.GetString("UPI_SERVICE_URL"),
		DepositsServiceURL:     viper.GetString("DEPOSITS_SERVICE_URL"),
		LoansServiceURL:        viper.GetString("LOANS_SERVICE_URL"),
		WealthServiceURL:       viper.GetString("WEALTH_SERVICE_URL"),
		RewardsServiceURL:      viper.GetString("REWARDS_SERVICE_URL"),
		ProfileServiceURL:      viper.GetString("PROFILE_SERVICE_URL"),
		NotificationServiceURL: viper.GetString("NOTIFICATION_SERVICE_URL"),
		RMServiceURL:           viper.GetString("RM_SERVICE_URL"),
		AnalyticsServiceURL:    viper.GetString("ANALYTICS_SERVICE_URL"),
	}
}
