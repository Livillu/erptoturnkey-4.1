package f050

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"fmt"
	//"erptoturnkey-4.1/turnkey"
	"github.com/gin-gonic/gin"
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


func FA0501S(c *gin.Context) {
	type Tojson struct {
		Rows  []common.FMain `json:"rows"`
		Total int            `json:"total"`
	}
	ct := common.InvoSearch{}
	c.ShouldBind(&ct)
	if len(ct.InvoiceDate1) == 10 {
		TG021 := ct.InvoiceDate1[:4] + ct.InvoiceDate1[5:7] + ct.InvoiceDate1[8:10]
		ct.InvoiceDate1 = TG021
		TG022 := ct.InvoiceDate2[:4] + ct.InvoiceDate2[5:7] + ct.InvoiceDate2[8:10]
		ct.InvoiceDate2 = TG022
	}
	if ct.InvoiceNumber != "" {
		rows := common.InvoDisplay(ct)
		jsonmsg := Tojson{*rows, len(*rows)}
		c.JSON(200, jsonmsg)
	}
}
func FA0501Sends(c *gin.Context) {
	errmsg := ""
	results := c.PostForm("msg")
	invoiceids := strings.Split(results, ",")
	for _, invoiceid := range invoiceids {
		invoice := strings.Split(invoiceid, ":")
		fmt.Println(invoice[0], invoice[1])
		//errmsg = A0501(invoice[0], invoice[1])
		if errmsg == "" {
			errmsg = "上傳成功...."
		}
	}
	c.String(200, errmsg)
}
func FA0501Send(c *gin.Context) {
	errmsg := ""
	invoiceid := c.PostForm("invoiceid")
	cancelReason := c.PostForm("cancelReason")
	errmsg = A0501(invoiceid, cancelReason)
	if errmsg == "" {
		errmsg = "上傳成功...."
	}
	c.String(200, errmsg)
}

//整批上傳
func A0501S(date, cancelReason string) string {
	errmsg := ""
	param := common.InvoiceSearch{date, "V", "2"}
	results := common.InvoiceLists(param)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"A0401", tmp, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {
			errmsg += A0501(tmp)
		}*/
		errmsg += A0501(tmp, cancelReason)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func A0501(invoiceid, cancelReason string) string {
	Mig := "A0501"
	var cancelInvoice = CancelInvoice{}
	cancelInvoice = *cancelInvoice.View(invoiceid) //包含CHECKED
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
			fsname := Mig + "-" + invoiceid + ".xml"
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

