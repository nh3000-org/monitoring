package config

import (
	"errors"
	"log"
	"net/url"
	"os"

	"strings"
	"time"
)

/*
*  The following fields need to be modified for your production
*  Environment to provide maximum security
*
*  These fields are meant to be distributed at compile time and
*  editable in the gui.
*
 */

var NODEUUID = "00000000-0000-0000-0000-000000000000"
var NODEALIAS = "default"

var NATS = &Natsjs{}
var PreferencesLocation = "/opt/monitoring/preferences.json"
var HashLocation = "/opt/monitoring/config.hash"


var NATSREPORT = &NatsjsREPORT{}
var NatsServer = "nats://192.168.88.232:4222"
var NatsCaroot = ""
var NatsClientcert = ""
var NatsClientkey = ""

// defaults
var NatsAdmin = "natsadmin"
var NatsUser = "natsoperator"
var NatsUserPassword = "gjjjjiii1234e55llk"
var NatsUserCommands = "natscommands"
var NatsUserCommandsPassword = "PASSWORD"
var NatsUserEvents = "natsevents"
var NatsUserEventsPassword = "PASSWORD"
var NatsUserDevices = "natsdevices"
var NatsUserDevicesPassword = "PASSWORD"
var NatsUserAuthorizations = "natsauthorizations"
var NatsUserAuthorizationsPassword = "PASSWORD"

var NatsQueuePassword = "987654321098765432109876"
var NatsQueueDurable = "snatsdurable"

var NatsNodeUUID string
var NatsAlias string



// default encryption
var KeyAes = []byte{35, 46, 57, 24, 85, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05}  // must be 16 bytes
var KeyHmac = []byte{36, 45, 53, 21, 87, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05} // must be 16 bytes
const MySecret string = "abd&1*~#^2^#s0^=)^^7%c34"                                   // must be 24 characters
const Password = "123456"                                                            // default password shipped with app
var PasswordHash string
var PreferedLanguage string



func GetDateTime(offsethours string) string {
	ct := time.Now()

	hours, e := time.ParseDuration(offsethours)
	if e != nil {
		log.Println("GDT", offsethours, e)
	}

	future := ct.Add(hours)

	return future.String()
}

var tos string

func ToString(s []string) string {
	if len(s) == 0 {
		return ""
	}
	tos = ""
	for x := 0; x < len(s); x++ {
		tos = tos + s[x] + "\n"

	}
	return tos
}
func DataStore(file string) string {

	return "./"
}

var deerr error

// var feerr error
var urlerr bool
var siperr bool
var certerr bool
var keyerr bool

func Edit(action string, value string) bool {
	if action == "date" {
		value = strings.Replace(value, " ", "T", 1)
		value = value + "Z"
		value = strings.Replace(value, " ", "T", 1)
		value = value + "Z"

		_, deerr = time.Parse(time.RFC3339, value)
		if deerr != nil {
			return true
		}

		return false
	}
	if action == "cvtbool" {
		if value == "True" {
			return true
		}
		if value == "False" {
			return false
		}

	}
	if action == "FILEEXISTS" {
		_, feerr := os.Stat(value)
		if errors.Is(feerr, os.ErrNotExist) {
			return true
		}
		return false
	}
	if action == "QUEUEPASSWORD" {
		if len(value) == 0 {
			return true
		}
		if len(value) != 24 {
			return true
		}
		return false
	}
	if action == "URL" {
		urlerr = strings.Contains(strings.ToLower(value), "nats://")
		if !urlerr {
			return true
		}
		urlerr = strings.Contains(value, ".")
		if !urlerr {
			return true
		}
		urlerr := strings.Contains(value, ":")
		if !urlerr {
			return true
		}

		return false
	}
	if action == "SIP" {
		siperr = strings.Contains(strings.ToLower(value), "sip://")
		if !siperr {
			return true
		}
		siperr = strings.Contains(value, ".")
		if !siperr {
			return true
		}
		siperr = strings.Contains(value, ":")
		if !siperr {
			return true
		}

		return false
	}
	if action == "STRING" {
		return len(value) == 0
	}

	if action == "CERTIFICATE" {
		certerr = strings.Contains(value, "-----BEGIN CERTIFICATE-----")
		if !certerr {
			return false
		}
		certerr = strings.Contains(value, "-----END CERTIFICATE-----")
		if !certerr {
			return false
		}
	}
	if action == "KEY" {

		keyerr = strings.Contains(value, "-----BEGIN RSA PRIVATE KEY-----")
		if !keyerr {
			return false
		}
		keyerr := strings.Contains(value, "-----END RSA PRIVATE KEY-----")
		if !keyerr {
			return false
		}
	}
	if action == "TRUEFALSE" {
		valid := strings.Contains(value, "True")
		if !valid {
			valid2 := strings.Contains(value, "False")
			if !valid2 {
				return false
			}
		}
	}
	return true
}

var link *url.URL
var linkerr error

func ParseURL(urlStr string) *url.URL {
	link, linkerr = url.Parse(urlStr)
	if linkerr != nil {
		return nil
	}

	return link
}
