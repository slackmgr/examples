package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	managerconfig "github.com/slackmgr/core/config"
)

type Config struct {
	LogJSON                 bool
	Verbose                 bool
	Location                string
	RestPort                string
	EncryptionKey           string
	SkipDatabaseCache       bool
	EnableMetrics           bool
	MetricsPort             string
	QueueMode               string
	DatabaseMode            string
	ManagerSettingsFilename string
	APISettingsFilename     string
	APIAlertsPerSecond      float64
	APIAllowedBurst         int
	MentionLookupTimeoutMs  int
	RecipientRouting        string
	Aws                     AwsConfig
	Postgres                PostgresConfig
	Slack                   SlackConfig
	Redis                   RedisConfig
	Auth                    AuthConfig
}

// Recipient routing modes (RECIPIENT_ROUTING), see recipient.go.
const (
	RecipientRoutingOff   = "off"   // recipient keys are ignored: alerts are routed by route key (default)
	RecipientRoutingEmail = "email" // a recipient key that is an email address routes the alert to that Slack user
)

// Authentication modes of the REST API (API_AUTH_MODE).
const (
	AuthModeOff     = "off"     // no authentication: all endpoints are open (default)
	AuthModeAPIKeys = "apikeys" // API keys from the API settings file (apiKeys)
	AuthModeOIDC    = "oidc"    // OIDC/OAuth2 access tokens
	AuthModeBoth    = "both"    // API keys first, then OIDC/OAuth2 access tokens
)

// AuthConfig configures authentication of the REST API.
type AuthConfig struct {
	Mode          string // AuthModeOff, AuthModeAPIKeys, AuthModeOIDC or AuthModeBoth
	Permissive    bool   // let requests without credentials through anonymously (for migrating clients)
	ClientBinding string // fill (core default), override or off
	OIDCIssuerURL string
	OIDCAudience  string
}

type AwsConfig struct {
	Region               string
	Key                  string
	SecretKey            string
	SessionToken         string // #nosec G117
	AssumeRole           string
	MaxRetryAttempts     int
	MaxRetryBackoffDelay time.Duration
	Concurrency          int64
	SqsEndpoint          string
	AlertQueue           SqsQueueConfig
	CommandQueue         SqsQueueConfig
	DynamoDB             DynamoDBConfig
}

type SqsQueueConfig struct {
	QueueName                string
	VisibilityTimeoutSeconds int32
	MaxNumberOfMessages      int32
	WaitTimeSeconds          int32
}

type DynamoDBConfig struct {
	TableName string
}

type PostgresConfig struct {
	Host                        string
	Port                        int
	User                        string
	Password                    string // #nosec G117
	Database                    string
	SSLMode                     string
	SSLRootCert                 string
	SSLCert                     string
	SSLKey                      string
	IssuesTable                 string
	AlertsTable                 string
	MoveMappingsTable           string
	ChannelProcessingStateTable string
	SchemaMigrationsTable       string
}

type SlackConfig struct {
	AppToken string
	BotToken string
}

type RedisConfig struct {
	Addr     string
	Username string
	Password string // #nosec G117
	DB       int
}

func New() *Config {
	return &Config{
		LogJSON:                 GetEnvBoolIfSet("LOG_JSON", true),
		Verbose:                 GetEnvBoolIfSet("VERBOSE", false),
		Location:                GetEnvIfSet("LOCATION", "Europe/Oslo"),
		RestPort:                GetEnvIfSet("REST_PORT", "8080"),
		EncryptionKey:           GetEnvIfSet("ENCRYPTION_KEY", ""),
		SkipDatabaseCache:       GetEnvBoolIfSet("SKIP_DATABASE_CACHE", false),
		EnableMetrics:           GetEnvBoolIfSet("ENABLE_METRICS", true),
		MetricsPort:             GetEnvIfSet("METRICS_PORT", "9090"),
		QueueMode:               GetEnvIfSet("QUEUE_MODE", "redis"),
		DatabaseMode:            GetEnvIfSet("DATABASE_MODE", "postgres"),
		ManagerSettingsFilename: GetEnvIfSet("MANAGER_SETTINGS_FILENAME", "manager-settings.yaml"),
		APISettingsFilename:     GetEnvIfSet("API_SETTINGS_FILENAME", "api-settings.yaml"),
		APIAlertsPerSecond:      GetEnvFloat64IfSet("API_ALERTS_PER_SECOND", 1),
		APIAllowedBurst:         GetEnvIntIfSet("API_ALLOWED_BURST", 5),
		MentionLookupTimeoutMs:  GetEnvIntIfSet("API_MENTION_LOOKUP_TIMEOUT_MS", 0),
		RecipientRouting:        GetEnvIfSet("RECIPIENT_ROUTING", RecipientRoutingOff),
		Aws: AwsConfig{
			Region:               GetEnvIfSet("AWS_REGION", ""),
			Key:                  GetEnvIfSet("AWS_ACCESS_KEY_ID", ""),
			SecretKey:            GetEnvIfSet("AWS_SECRET_ACCESS_KEY", ""),
			SessionToken:         GetEnvIfSet("AWS_SESSION_TOKEN", ""),
			AssumeRole:           GetEnvIfSet("AWS_ASSUME_ROLE", ""),
			MaxRetryAttempts:     GetEnvIntIfSet("AWS_MAX_RETRY_ATTEMPTS", 5),
			MaxRetryBackoffDelay: GetEnvSecondsIfSet("AWS_MAX_RETRY_BACKOFF_DELAY", 30),
			Concurrency:          int64(GetEnvIntIfSet("AWS_CONCURRENCY", 10)),
			SqsEndpoint:          GetEnvIfSet("AWS_SQS_ENDPOINT", ""),
			AlertQueue: SqsQueueConfig{
				QueueName:                GetEnvIfSet("AWS_SQS_ALERT_QUEUE_NAME", ""),
				VisibilityTimeoutSeconds: int32(GetEnvIntIfSet("AWS_SQS_ALERT_QUEUE_VISIBILITY_TIMEOUT_SECONDS", 30)), // #nosec G115
				MaxNumberOfMessages:      int32(GetEnvIntIfSet("AWS_SQS_ALERT_QUEUE_MAX_NUMBER_OF_MESSAGES", 10)),     // #nosec G115
				WaitTimeSeconds:          int32(GetEnvIntIfSet("AWS_SQS_ALERT_QUEUE_WAIT_TIME_SECONDS", 20)),          // #nosec G115
			},
			CommandQueue: SqsQueueConfig{
				QueueName:                GetEnvIfSet("AWS_SQS_COMMAND_QUEUE_NAME", ""),
				VisibilityTimeoutSeconds: int32(GetEnvIntIfSet("AWS_SQS_COMMAND_QUEUE_VISIBILITY_TIMEOUT_SECONDS", 30)), // #nosec G115
				MaxNumberOfMessages:      int32(GetEnvIntIfSet("AWS_SQS_COMMAND_QUEUE_MAX_NUMBER_OF_MESSAGES", 10)),     // #nosec G115
				WaitTimeSeconds:          int32(GetEnvIntIfSet("AWS_SQS_COMMAND_QUEUE_WAIT_TIME_SECONDS", 20)),          // #nosec G115
			},
			DynamoDB: DynamoDBConfig{
				TableName: GetEnvIfSet("AWS_DYNAMODB_TABLE_NAME", ""),
			},
		},
		Postgres: PostgresConfig{
			Host:                        GetEnvIfSet("POSTGRES_HOST", ""),
			Port:                        GetEnvIntIfSet("POSTGRES_PORT", 0),
			User:                        GetEnvIfSet("POSTGRES_USER", ""),
			Password:                    GetEnvIfSet("POSTGRES_PASSWORD", ""),
			Database:                    GetEnvIfSet("POSTGRES_DATABASE", ""),
			SSLMode:                     GetEnvIfSet("POSTGRES_SSL_MODE", "disable"),
			SSLRootCert:                 GetEnvIfSet("POSTGRES_SSL_ROOT_CERT", ""),
			SSLCert:                     GetEnvIfSet("POSTGRES_SSL_CERT", ""),
			SSLKey:                      GetEnvIfSet("POSTGRES_SSL_KEY", ""),
			IssuesTable:                 GetEnvIfSet("POSTGRES_ISSUES_TABLE", "issues"),
			AlertsTable:                 GetEnvIfSet("POSTGRES_ALERTS_TABLE", "alerts"),
			MoveMappingsTable:           GetEnvIfSet("POSTGRES_MOVE_MAPPINGS_TABLE", "move_mappings"),
			ChannelProcessingStateTable: GetEnvIfSet("POSTGRES_CHANNEL_PROCESSING_STATE_TABLE", "channel_processing_state"),
			SchemaMigrationsTable:       GetEnvIfSet("POSTGRES_SCHEMA_MIGRATIONS_TABLE", "schema_migrations"),
		},
		Slack: SlackConfig{
			AppToken: GetEnvIfSet("SLACK_APP_TOKEN", ""),
			BotToken: GetEnvIfSet("SLACK_BOT_TOKEN", ""),
		},
		Redis: RedisConfig{
			Addr:     GetEnvIfSet("REDIS_ADDR", ""),
			Password: GetEnvIfSet("REDIS_PASSWORD", ""),
			Username: GetEnvIfSet("REDIS_USERNAME", ""),
			DB:       GetEnvIntIfSet("REDIS_DB", 0),
		},
		Auth: AuthConfig{
			Mode:          GetEnvIfSet("API_AUTH_MODE", AuthModeOff),
			Permissive:    GetEnvBoolIfSet("API_AUTH_PERMISSIVE", false),
			ClientBinding: GetEnvIfSet("API_CLIENT_BINDING", ""),
			OIDCIssuerURL: GetEnvIfSet("OIDC_ISSUER_URL", ""),
			OIDCAudience:  GetEnvIfSet("OIDC_AUDIENCE", "slackmgr-api"),
		},
	}
}

func (c *Config) GetManagerCfg() *managerconfig.ManagerConfig {
	managerCfg := managerconfig.NewDefaultManagerConfig()

	managerCfg.SlackClient.BotToken = c.Slack.BotToken
	managerCfg.SlackClient.AppToken = c.Slack.AppToken
	managerCfg.EncryptionKey = c.EncryptionKey
	managerCfg.Location = c.Location
	managerCfg.SkipDatabaseCache = c.SkipDatabaseCache

	return managerCfg
}

func (c *Config) GetAPICfg() *managerconfig.APIConfig {
	apiCfg := managerconfig.NewDefaultAPIConfig()

	apiCfg.Verbose = c.Verbose
	apiCfg.LogJSON = c.LogJSON
	apiCfg.RestPort = c.RestPort
	apiCfg.SlackClient.BotToken = c.Slack.BotToken
	apiCfg.SlackClient.AppToken = c.Slack.AppToken
	apiCfg.EncryptionKey = c.EncryptionKey
	// Total time for looking up email mentions and user group handles per request. Zero means the default (5 seconds).
	apiCfg.MentionLookupTimeoutMs = c.MentionLookupTimeoutMs
	apiCfg.RateLimitPerAlertChannel = &managerconfig.RateLimitConfig{
		AlertsPerSecond: c.APIAlertsPerSecond,
		AllowedBurst:    c.APIAllowedBurst,
	}

	// Only used when authentication is enabled (see configureAuth in auth.go).
	apiCfg.Auth = &managerconfig.AuthConfig{
		Permissive:    c.Auth.Permissive,
		ClientBinding: c.Auth.ClientBinding,
	}

	return apiCfg
}

func GetEnvIfSet(envVar, defaultValue string) string {
	if val, ok := os.LookupEnv(envVar); ok {
		return val
	}

	return defaultValue
}

func GetEnvIntIfSet(envVar string, defaultValue int) int {
	str := os.Getenv(envVar)

	if str != "" {
		val, err := strconv.Atoi(str)
		if err != nil {
			panic(fmt.Sprintf("failed to parse environment variable %s as int: %v", envVar, err))
		}

		return val
	}

	return defaultValue
}

func GetEnvFloat64IfSet(envVar string, defaultValue float64) float64 {
	str := os.Getenv(envVar)

	if str != "" {
		val, err := strconv.ParseFloat(str, 64)
		if err != nil {
			panic(fmt.Sprintf("failed to parse environment variable %s as float64: %v", envVar, err))
		}

		return val
	}

	return defaultValue
}

func GetEnvSecondsIfSet(envVar string, defaultValue int) time.Duration {
	val := GetEnvIntIfSet(envVar, defaultValue)

	return time.Duration(val) * time.Second
}

func GetEnvBoolIfSet(envVar string, defaultValue bool) bool {
	str := os.Getenv(envVar)

	if str != "" {
		val, err := strconv.ParseBool(str)
		if err != nil {
			panic(fmt.Sprintf("failed to parse environment variable %s as bool: %v", envVar, err))
		}

		return val
	}

	return defaultValue
}
