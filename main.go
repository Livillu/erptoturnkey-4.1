package main

import (
	"erptoturnkey-4.1/bases"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"github.com/gin-gonic/gin"
	"erptoturnkey-4.1/a010"
	//"erptoturnkey-4.1/a020"
	//"erptoturnkey-4.1/a030"
	//"erptoturnkey-4.1/a040"
	//"erptoturnkey-4.1/a050"
	//"erptoturnkey-4.1/b010"
	//"erptoturnkey-4.1/b020"
	"erptoturnkey-4.1/f040"
	"erptoturnkey-4.1/g040"
	"erptoturnkey-4.1/f050"
	//"erptoturnkey-4.1/f070"
	//"erptoturnkey-4.1/e041"
	//"erptoturnkey-4.1/e042"
	"fmt"
	//"sync"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const MailTo = "ray@dasesing.com"

func tt1() {
	app := common.InvoiceSearch{"count1", "count2", ""}
	t := reflect.TypeOf(app)
	v := reflect.ValueOf(app)
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).CanInterface() {
			fmt.Printf("%s %s = %v -tag:%s \n",
				t.Field(i).Name,
				t.Field(i).Type,
				v.Field(i).Interface(),
				t.Field(i).Tag)
		}
	}
}
func gomail(c common.SendMailContex) {
	fmt.Println("Into Go")
	errmsg := c.SendMail()
	if errmsg != nil {
		fmt.Println(errmsg)
	}
}
func init() {
	common.Msg = []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
}
func reportxml() {
	dtimes := "60m"
	arg_counts := len(os.Args)
	if arg_counts == 2 {
		_, err := strconv.Atoi(os.Args[1])
		if err == nil {
			dtimes = os.Args[1] + "m"
		}
	}
	ms, _ := time.ParseDuration(dtimes)
	for {
		c := turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{}
		parmat.ReceiveDate = time.Now().Format("20060102")
		parmat.Status = "C','E"
		data := c.Views(parmat)
		for _, turnkeyMessage := range *data {
			f040.ChangState(turnkeyMessage.InvoiceNumber, turnkeyMessage.Status)
		}
		time.Sleep(ms)
	}
}
func startp() {
	tmp, tmp1 := common.GetCurrentTime()
	fmt.Println("This Date:", tmp, "This time:", tmp1)
	arg_counts := len(os.Args)
	fmt.Println("This Main Paramter Counts:", arg_counts)
	for i := 0; i < arg_counts; i++ {
		fmt.Println("This Main Paramter Values:", os.Args[i])
	}
	/*var wg sync.WaitGroup
	errmsg := "Err Test mail"
	if errmsg != "" {
		wg.Add(1)
		senderr := common.SendMailContex{"", MailTo, "GO A0101 Error", errmsg}
		go func() {
			defer wg.Done()
			gomail(senderr)
		}()
		wg.Wait()
	}*/
	fmt.Println("start web:Localhost:9090")
	r := gin.Default()
	r.Static("js/", "./js")
	r.GET("./", func(c *gin.Context) {
		tmp := c.Request.Header.Get("User-Agent")
		s := strings.Index(tmp, "(") + 1
		e := strings.Index(tmp, ")")
		tp := tmp[s:e]
		tps := strings.Split(tp, ";")
		fmt.Println(tps[0])
		switch tps[0] {
		case "Windows NT 5.0":
			tmp = "Win2K"
		case "Windows NT 5.1":
			tmp = "XP"
		case "Windows NT 6.0":
			tmp = "Vista"
		case "Windows NT 6.1":
			tmp = "Win7"
		case "Windows NT 6.2":
			tmp = "Win8"
		case "Windows NT 6.3":
			tmp = "Win81"
		default:
			tmp = tps[0]
		}
		fmt.Println(tmp, tps[1], tps[2])
		bases.FileToHtmlContext(c, "master.html", nil)
	})
}

func main() {
	//go build -ldflags "-H windowsgui"
	/*var wg sync.WaitGroup
	errmsg := "Err Test mail"
	if errmsg != "" {
		wg.Add(1)
		senderr := common.SendMailContex{"", MailTo, "GO A0101 Error", errmsg}
		go func() {
			defer wg.Done()
			gomail(senderr)
		}()
		wg.Wait()
	}*/
	//go reportxml()
	fmt.Println("start web:Localhost:9090")
	r := gin.Default()
	r.Static("js/", "./js")
	r.GET("./", func(c *gin.Context) {
		bases.FileToHtmlContext(c, "master.html", nil)
	})
	r.GET("index", func(c *gin.Context) {
		bases.FileToHtmlContext(c, "master.html", nil)
	})
	r.GET("F0401", func(c *gin.Context) {
		bases.FileToHtmlContext(c, "MA0401.html", nil)
	})
	r.GET("F0501", func(c *gin.Context) {
		bases.FileToHtmlContext(c, "MA0501.html", nil)
	})
	r.POST("PrintF0401", func(c *gin.Context) {
		invoice := c.PostForm("invoice")
		m := f040.F0401Print(invoice)
		bases.FileToHtmlContext(c, "PA0401.html", m)
	})
	r.GET("A0101", a010.FA0101S) //'80727665'
	r.GET("GetF0401", f040.FA0401S) //'80727665'
	r.POST("SendF0401", f040.FA0401Send)
	r.GET("ExportPdf", f040.PdfF0401s)
	r.GET("GetG0401", g040.PdfB0401) //'80727665'
	r.GET("GetF0501", f050.FA0501S) //'80727665'
	r.POST("SendF0501", f050.FA0501Send)
	r.POST("SendF0501s", f050.FA0501Sends)
	r.Run(":9090")
}
