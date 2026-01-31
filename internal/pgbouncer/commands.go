package pgbouncer

// ShowCommands lists all PgBouncer SHOW commands supported by pgbt.
var ShowCommands = []string{
	"HELP",
	"CONFIG",
	"DATABASES",
	"FDS",
	"POOLS",
	"CLIENTS",
	"SERVERS",
	"SOCKETS",
	"ACTIVE_SOCKETS",
	"LISTS",
	"VERSION",
	"STATS",
	"STATS_TOTALS",
	"STATS_AVERAGES",
	"TOTALS",
	"PEER_POOLS",
	"USERS",
	"PEERS",
	"MEM",
	"DNS_HOSTS",
	"DNS_ZONES",
	"STATE",
}
