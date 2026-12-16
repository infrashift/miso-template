package whac

// Allowlist entries for false positives: test fixtures and documented examples.
// Rotate a real secret. Do not allowlist it.
// Add one entry for each finding, with the reason.

allowlist: fingerprints: "whac1:8cb1e97c9e321c1ce049638aed6f758faeff5e058587ff71bc514a938f789ce8": "config/config_test.go: the test reads or writes the path of a test file or a field of a test configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:461d6224ce5ab4a4f3c15fce1c08119d22c91baff93ac7c96146149296a3f2df": "config/config_test.go: the test reads or writes the path of a test file or a field of a test configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:05113c473aca41e639a2f9d2bf048069e8dae3175118f6d413fbb0191dbe23eb": "config/config_test.go: the test reads or writes the path of a test file or a field of a test configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:4d93a174454134d2fb2dd08e5e1082ef7ff548df4e024f33a2f85bace78833fe": "config/config_test.go: the test reads or writes the path of a test file or a field of a test configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:7527690f35ce5fc23710338d92ee7a831975768cb3a93eb703a1622c84197a22": "config/config_test.go: the test reads or writes the path of a test file or a field of a test configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:0dab9a9db3b87b0b19136c02a3e63f8ce6302c4da2bba05a43bd0fa4af564a4e": "config/openbao.go: Copy gives a field of the configuration to the copy. The value is code, not a secret."
allowlist: fingerprints: "whac1:268aa90e6cd49010b7db70411860f384c7074da73a290f147cd4a599eb85d38b": "config/openbao.go: Copy gives a field of the configuration to the copy. The value is code, not a secret."
allowlist: fingerprints: "whac1:b1ce193c0ce16b4a6acf8ea9540dcf28cf59b148b72de19759bdebe89d67ace9": "config/openbao.go: Copy gives a field of the configuration to the copy. The value is code, not a secret."
allowlist: fingerprints: "whac1:6aba82a9e2bd7f966ee5af99d57e5e05ff6391b49890a0d41dd038cd06503681": "config/openbao.go: Copy gives a field of the configuration to the copy. The value is code, not a secret."
allowlist: fingerprints: "whac1:218e1453afe06a987fbe8591be3ed993efeb9adfb40a91772118bb9447d87ae4": "dependency/openbao_agent_token.go: OpenBaoAgentTokenSleepTime gets a constant with a time. The value is not a secret."
allowlist: fingerprints: "whac1:43abb40f3a04ac36ca9344d90bc275adb0f15e561456ef8fa8a372e5e1fc0baf": "dependency/openbao_list_test.go: secretsPath gets the path of a test secrets engine. The value is a path, not a secret."
allowlist: fingerprints: "whac1:88dc184c453682220adbb7ea0220dbe8ccb724c665d0b135c28a30fdfbe6515e": "dependency/openbao_list_test.go: secretsPath gets the path of a test secrets engine. The value is a path, not a secret."
allowlist: fingerprints: "whac1:36d756e42612b6d41905eb6656691e3a235cdd26e2c5b040e3abbd121148116d": "manager/runner.go: the fields of the client input get the result of config.StringVal. The value is code, not a secret."
allowlist: fingerprints: "whac1:a42cb2508224c7d818ff47f4288f3af5abdc63d155493107757d4396b7afeac5": "template/template_test.go: the test makes sure that an error hides this token. The token is not real."
allowlist: fingerprints: "whac1:3bdb9bc0b4987187d3100c2052329c92cbe0c21aeb520f6bd2dda4cf028815b9": "watch/openbao_token.go: tokenFile gets the path of the token file from the configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:9477e96f8def5bc93f3b694909db6be3eb279c6dbc6dade126aa3fab48eee0b6": "watch/watch_test.go: tokenRoleId gets the result of a function call in a test. The value is code, not a secret."
allowlist: fingerprints: "whac1:fb32ac73c87927c4d2d37a994cfe0ed5df42740f33b4dac5f94666b75944fbfc": "dependency/client_set.go: HttpAuth gets a struct with the name and the password from the configuration. The value is code, not a secret."
allowlist: fingerprints: "whac1:8b13a0e4d04acd1f055318740aaceb9078775906b2ddc41b95c655384412ec28": "logging/syslog.go: AUTHPRIV is the name of a syslog facility, and LOG_AUTHPRIV is a constant of Go. The value is code, not a secret."
allowlist: fingerprints: "whac1:d80dbbd6ce1b97081259a7cae9398cb5067a4c366df5dc5e8da8423f79ee3c5e": "dependency/openbao_common.go: transformSecret gives a field of the API response to the copy. The value is code, not a secret."
