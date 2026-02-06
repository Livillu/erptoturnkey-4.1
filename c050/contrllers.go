package c050

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"fmt"
	//"erptoturnkey-4.1/turnkey"
	"io/ioutil"
	"strings"
)

//整批上傳
func C0501S(date string) string {
	errmsg := ""
	param := common.InvoiceSearch{date, "V", "1"}
	results := common.InvoiceLists(param)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"C0401", tmp, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {
			errmsg += C0501(tmp)
		}*/
		errmsg += C0501(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func C0501(invoiceid string) string {
	Mig := "C0501"
	fsname := Mig + "-" + invoiceid + ".xml"
	var cancelInvoice = CancelInvoice{}
	cancelInvoice = *cancelInvoice.View(invoiceid)
	errmsg := cancelInvoice.Checked()
	if string(cancelInvoice.CancelInvoiceNumber) != "" && errmsg == "" {
		cancelInvoice.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		cancelInvoice.Head = "http://www.w3.org/2001/XMLSchema-instance"
		cancelInvoice.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"

		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(cancelInvoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	if errmsg != "" {
		errmsg = "發票號碼[" + invoiceid + "]:" + errmsg + "\n"
		fmt.Println(errmsg)
	}
	return errmsg
}
