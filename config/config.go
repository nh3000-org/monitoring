package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	//tcell "github.com/gdamore/tcell/v2"

	"github.com/gdamore/tcell/v2"
	"github.com/google/uuid"
	"github.com/rivo/tview"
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
var NatsServer = "nats://127.0.0.1:4222"
var NatsCaroot = "/opt/monitoring/ca-root.pem"
var NatsClientcert = "/opt/monitoring/server.pem"
var NatsClientkey = "/opt/monitoring/server-key.pem"

// defaults
var NatsAdmin = "natsadmin"
var NatsAdminPassword = "hjscr44iod"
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

var NatsNodeUUID string
var NatsAlias string

// default encryption
var KeyAes = []byte{35, 46, 57, 24, 85, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05}  // must be 16 bytes
var KeyHmac = []byte{36, 45, 53, 21, 87, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05} // must be 16 bytes
const MySecret string = "abd&1*~#^2^#s0^=)^^7%c34"                                   // must be 24 characters
const Password = "123456"                                                            // default password shipped with app
var PasswordHash string
var PreferedLanguage string

// vars for setup
var app *tview.Application
var form *tview.Form
var rpdata []byte
var rperr error
var rperrunmarshal error

func setup() bool {

	NODEUUID = uuid.New().String() // random v4
	app = tview.NewApplication().SetTitle("Setup ")

	form = tview.NewForm()
	form.SetBackgroundColor(tcell.ColorBlack)
	form.SetBorder(true).SetTitle("Setup Preferences").SetTitleAlign(tview.AlignLeft)
	form.AddInputField("Nats Server For Master", NatsServer, 30, nil, nil)
	form.AddInputField("Nats Leaf Node UUID", NODEUUID, 30, nil, nil)
	form.AddInputField("nats Leaf Node Alias", NODEALIAS, 30, nil, nil)
	form.AddInputField("NatsCaroot File Location", NatsCaroot, 60, nil, nil)

	form.AddInputField("NatsClientcert", NatsClientcert, 60, nil, nil)

	form.AddInputField("NatsCaclient", NatsClientkey, 60, nil, nil)

	form.AddInputField("Nats Queue Password 24", NatsQueuePassword, 24, nil, nil)
	form.AddButton("Save", func() { SavePreferences() })
	form.AddButton("Quit", func() { app.Stop() })

	app.SetRoot(form, true).Run()

	return true
}

var dropcr string

//go:embed efs/nats.conf
var natsconf string

//go:embed efs/nats.service
var natsservice string

//go:embed efs/startnats.sh
var startnats string

//go:embed efs/ca-config.json
var ca_config string

//go:embed efs/ca-root.json
var ca_root string

//go:embed efs/ca-root-csr.json
var ca_root_csr string

//go:embed efs/intermediate-ca.json
var intermediate_ca string

//go:embed efs/client-csr.json
var client_csr string

//go:embed efs/server-csr.json
var server_csr string
var flex *tview.Flex
var mcp tview.Table
var msgv tview.TextView

func SavePreferences() {
	app.Stop()
	var cfg map[string]any = make(map[string]any)
	NatsCarootrd, err := os.ReadFile(NatsCaroot)
	log.Println(NatsCaroot + " natscaroot" + string(NatsCarootrd))
	if err != nil {
		log.Fatal(err)
	}
	dropcr = strings.ReplaceAll(string(NatsCarootrd), "\r", "")
	NatsCaroot = dropcr
	//log.Println("Decoded ca root", string(NatsCarootrd))
	NatsClientkeyrd, err := os.ReadFile(NatsClientkey)
	if err != nil {
		log.Fatal(err)
	}
	dropcr = strings.ReplaceAll(string(NatsClientkeyrd), "\r", "")
	NatsClientkey = dropcr

	NatsClientcertrd, err := os.ReadFile(NatsClientcert)
	if err != nil {
		log.Fatal(err)
	}
	dropcr = strings.ReplaceAll(string(NatsClientcertrd), "\r", "")
	NatsClientcert = dropcr
	dropcr = ""
	cfg["NODEUUID"] = Encrypt(NODEUUID, MySecret)
	cfg["NODEALIAS"] = Encrypt(NODEALIAS, MySecret)
	cfg["NatsCaroot"] = Encrypt(NatsCaroot, MySecret)
	log.Println("NatsCaroot write", NatsCaroot)
	cfg["NatsCakey"] = Encrypt(NatsClientkey, MySecret)
	cfg["NatsCaclient"] = Encrypt(NatsClientcert, MySecret)
	cfg["NatsQueuePassword"] = Encrypt(NatsQueuePassword, MySecret)

	jdata, jerr := json.Marshal(cfg)
	if jerr != nil {
		log.Printf(fmt.Sprintf("ERROR Preferences Write Error Cancelling setup...: %v", jerr, "\n"))

	}
	wrterr := os.WriteFile(PreferencesLocation, jdata, 0644)
	if wrterr != nil {
		log.Printf(fmt.Sprintf("ERROR Preferences Write Error Cancelling setup...: %v", wrterr, "\n"))
	}

	natsconf := strings.Replace(string(natsconf), "NATSADMINPASSWORD", NatsAdminPassword, -1)
	log.Println(fmt.Sprintf("NATSCONF: %s", natsconf, "\n"))
	// write nats.conf file
	os.WriteFile("/opt/monitoring/nats.conf", []byte(natsconf), 0644)

	os.WriteFile("/opt/monitoring/nats.service", []byte(natsservice), 0644)

	os.WriteFile("/opt/monitoring/startnats.sh", []byte(startnats), 0644)

	os.WriteFile("/opt/monitoring/ca-config.json", []byte(ca_config), 0644)
	os.WriteFile("/opt/monitoring/ca-root.json", []byte(ca_root), 0644)
	os.WriteFile("/opt/monitoring/ca-root-csr.json", []byte(ca_root_csr), 0644)
	os.WriteFile("/opt/monitoring/intermediate-ca.json", []byte(intermediate_ca), 0644)
	os.WriteFile("/opt/monitoring/client-csr.json", []byte(client_csr), 0644)
	os.WriteFile("/opt/monitoring/server-csr.json", []byte(server_csr), 0644)

	os.WriteFile("/opt/monitoring/startnats.sh", []byte(startnats), 0644)

	// stop nats.service if running
	log.Println("Stopping nats.service...")
	exec.Command("sudo", "systemctl", "stop", "nats.service").Run()
	// enable nats.service
	log.Println("Enabling nats.service...")
	exec.Command("sudo", "systemctl", "enable", "nats.service").Run()
	// copy nats,service to /etc/systemd/system/nats.service
	log.Println("Copying nats.service...")
	exec.Command("sudo", "cp", "/opt/monitoring/nats.service", "/etc/systemd/system/nats.service").Run()
	// perform sudo systemctl daemon-reload
	log.Println("Reloading systemd...")
	exec.Command("sudo", "systemctl", "daemon-reload").Run()

	log.Println("Setup complete.  Please restart the dashboard.")

}

func ReadPreferences() {
	rpdata, rperr = os.ReadFile(PreferencesLocation)
	if rperr != nil {
		log.Println("ERROR Preferences readerr Running setup... ", rperr)
		if setup() {
			log.Println("Setup complete.  Please restart the dashboard.")
			os.Exit(0)
		}
	}
	var cfg map[string]any
	rperrunmarshal = json.Unmarshal(rpdata, &cfg)
	if rperrunmarshal != nil {
		log.Println("ERROR Preferences err unmarshal ", rperrunmarshal)
	}
	//NatsCaroot = Decrypt(fmt.Sprintf("%v", cfg["NatsCaroot"]), MySecret)
	NatsClientkey = Decrypt(fmt.Sprintf("%v", cfg["NatsCakey"]), MySecret)
	NatsClientcert = Decrypt(fmt.Sprintf("%v", cfg["NatsCaclient"]), MySecret)
	NatsQueuePassword = Decrypt(fmt.Sprintf("%v", cfg["NatsQueuePassword"]), MySecret)
	NewNatsJS()

}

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
