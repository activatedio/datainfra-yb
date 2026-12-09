package yb

// DefaultPort is the default YSQL port for a YugabyteDB cluster.
const DefaultPort = 5433

// Config represents the configuration for a YugabyteDB YSQL connection.
//
// The `json` tags here do not configure cs: cs reads a `key` tag, and where
// none is present it derives the key from the Go field name with a lowerCamel
// that lowercases a leading run of capitals. So EnableSQLLogging binds from
// `enableSqllogging` and not from the `enableSqlLogging` its json tag prints
// — which is why it now carries an explicit key tag pinning what it already
// binds. A field whose name begins with an acronym needs that tag; the rest
// derive to what a reader would predict.
type Config struct {

	// Hosts specifies the YSQL host addresses of the YugabyteDB cluster nodes.
	Hosts []string `json:"hosts"`

	// Port specifies the YSQL port. Defaults to 5433 when unset.
	Port int `json:"port"`

	// Username specifies the database user to connect as.
	Username string `json:"username"`

	// Password specifies the password for the database user.
	Password string `json:"password"`

	// Name specifies the name of the database to connect to.
	Name string `json:"name"`

	// EnableDefaultTransaction determines whether gorm wraps every write in a transaction.
	EnableDefaultTransaction bool `json:"enableDefaultTransaction"`

	// EnableSQLLogging determines whether SQL statement logging is enabled.
	// The key is `enableSqllogging`, pinned rather than tidied: kit's
	// published configuration reference lists it verbatim, so renaming it
	// would silently orphan config written from those pages.
	EnableSQLLogging bool `json:"enableSqlLogging" key:"enableSqllogging"`

	// MaxIdleConns optionally overrides the maximum number of idle connections in the pool.
	MaxIdleConns *int `json:"maxIdleConns"`

	// SSLMode is libpq's sslmode (disable, require, verify-ca, verify-full),
	// passed to the postgres driver as datagorm.Config.SSLMode. Empty is the
	// driver default. The key is `sslmode`, the spelling datagorm.Config's
	// untagged field binds, so a config written for either backend reads the
	// same.
	SSLMode string `json:"sslmode" key:"sslmode"`

	// SSLRootCert is the path to the CA bundle that verifies the server, for
	// the verify-* modes. The key is `sslrootCert`, as datagorm.Config's.
	SSLRootCert string `json:"sslrootCert" key:"sslrootCert"`
}
