package c070

import (
	"bytes"
	"encoding/xml"
	//"fmt"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"io/ioutil"
)

//個別上傳========================================
func C0701(invoiceid, reson string) string {
	Mig := "C0701"
	var voidInvoice = VoidInvoice{}
	voidInvoice = voidInvoice.View(invoiceid, reson)
	errmsg := voidInvoice.Checked()
	if string(voidInvoice.VoidInvoiceNumber) != "" && errmsg == "" {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"C0401", invoiceid, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {*/
		voidInvoice.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		voidInvoice.Head = "http://www.w3.org/2001/XMLSchema-instance"
		voidInvoice.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(voidInvoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			fsname := Mig + "-" + invoiceid + ".xml"
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
			errmsg += turnkey.InvoiceInsert(Mig, invoiceid)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
		//}

	}
	return errmsg
}
