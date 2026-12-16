// SPDX-License-Identifier: MPL-2.0

// The schema of the configuration files of Miso Template (ADR-0006). A key that
// is not in the schema is an error. docs/configuration.md describes each key.

// A time, for example "250ms", "5s" or "1h30m". A number without a unit is an
// error.
#Duration: =~"^(0|([0-9]+([.][0-9]+)?(ns|us|µs|ms|s|m|h))+)$"

// The name of a signal, for example "SIGHUP". An empty text disables the signal.
#Signal: string

// The mode of a file: three octal digits in a text, for example "0640".
#FileMode: =~"^0?[0-7]{3}$"

// A text goes to the shell. A list starts the program without a shell.
#Command: string | [...string]

#Config: {
	miso?:                 #Miso
	openbao?:              #OpenBao
	template?:             [...#Template]
	exec?:                 #Exec
	deduplicate?:          #Deduplicate
	default_delimiters?:   #Delimiters
	wait?:                 #Wait
	syslog?:               #Syslog
	log_file?:             #LogFile
	log_level?:            string
	kill_signal?:          #Signal
	reload_signal?:        #Signal
	max_stale?:            #Duration
	block_query_wait?:     #Duration
	pid_file?:             string
	template_error_fatal?: bool
	err_on_failed_lookup?: bool
	once?:                 bool
}

#Miso: {
	address?:    string
	namespace?:  string
	token?:      string
	token_file?: string
	auth?:       #Auth
	retry?:      #Retry
	ssl?:        #SSL
	transport?:  #Transport
}

#OpenBao: {
	address?:                        string
	enabled?:                        bool
	namespace?:                      string
	token?:                          string
	openbao_agent_token_file?:       string
	renew_token?:                    bool
	unwrap_token?:                   bool
	client_user_agent?:              string
	default_lease_duration?:         #Duration
	lease_renewal_threshold?:        number & >0 & <=1
	k8s_auth_role_name?:             string
	k8s_service_account_token?:      string
	k8s_service_account_token_path?: string
	k8s_service_mount_path?:         string
	retry?:                          #Retry
	ssl?:                            #SSL
	transport?:                      #Transport
}

#Template: {
	source?:               string
	contents?:             string
	destination?:          string
	create_dest_dirs?:     bool
	perms?:                #FileMode
	user?:                 string
	group?:                string
	backup?:               bool
	error_on_missing_key?: bool
	error_fatal?:          bool
	function_denylist?:    [...string]
	sandbox_path?:         string
	left_delimiter?:       string
	right_delimiter?:      string
	wait?:                 #Wait
	exec?:                 #Exec

	// Old keys. Use exec, user, group and function_denylist.
	command?:            #Command
	command_timeout?:    #Duration
	uid?:                int
	gid?:                int
	function_blacklist?: [...string]
}

#Exec: {
	command?:       #Command
	enabled?:       bool
	env?:           #Env
	kill_signal?:   #Signal
	kill_timeout?:  #Duration
	reload_signal?: #Signal
	splay?:         #Duration
	timeout?:       #Duration
}

#Env: {
	pristine?:  bool
	custom?:    [...=~"^[^=]+="]
	allowlist?: [...string]
	denylist?:  [...string]

	// Old keys. Use allowlist and denylist.
	whitelist?: [...string]
	blacklist?: [...string]
}

// A text has the form "MIN" or "MIN:MAX".
#Wait: string | {
	enabled?: bool
	min?:     #Duration
	max?:     #Duration
}

#Auth: {
	enabled?:  bool
	username?: string
	password?: string
}

#Retry: {
	enabled?:     bool
	attempts?:    int & >=0
	backoff?:     #Duration
	max_backoff?: #Duration
}

#SSL: {
	enabled?:       bool
	verify?:        bool
	cert?:          string
	key?:           string
	ca_cert?:       string
	ca_cert_bytes?: string
	ca_path?:       string
	server_name?:   string
}

#Transport: {
	dial_keep_alive?:         #Duration
	dial_timeout?:            #Duration
	disable_keep_alives?:     bool
	idle_conn_timeout?:       #Duration
	max_idle_conns?:          int
	max_idle_conns_per_host?: int
	max_conns_per_host?:      int
	tls_handshake_timeout?:   #Duration
}

#Deduplicate: {
	enabled?:          bool
	max_stale?:        #Duration
	prefix?:           string
	ttl?:              #Duration
	block_query_wait?: #Duration
}

#Delimiters: {
	left?:  string
	right?: string
}

#Syslog: {
	enabled?:  bool
	facility?: string
	name?:     string
}

#LogFile: {
	path?:                string
	log_rotate_bytes?:    int & >=0
	log_rotate_duration?: #Duration
	log_rotate_max_files?: int
}
