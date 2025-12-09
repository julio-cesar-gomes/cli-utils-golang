package utils

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func GetChromeScreenShot(site string, quality int) {
	screenShotURL := fmt.Sprintf("https://%s/", site)
	var buffer []byte
	var ext string = "png"
	if quality < 100 {
		ext = "jpg"
	}
	log.Printf("Capiturando a tela do site: %s \n", screenShotURL)

	var options []chromedp.ExecAllocatorOption
	options = append(options, chromedp.WindowSize(1000, 1000))
	options = append(options, chromedp.DefaultExecAllocatorOptions[:]...)
	actx, acancel := chromedp.NewExecAllocator(context.Background(), options...)
	defer acancel()

	ctx, cancel := chromedp.NewContext(actx)
	defer cancel()

	tasks := chromedp.Tasks{
		chromedp.Navigate(screenShotURL),
		chromedp.Sleep(3* time.Second),
		chromedp.CaptureScreenshot(&buffer),
	}
	if err := chromedp.Run(ctx, tasks); err != nil {
		log.Fatal(err)
	}
	filename := fmt.Sprintf("%s-%d-standard.%s", strings.Replace(site, "/", "-", -1), time.Now().UTC().Unix(), ext)
	if err := ioutil.WriteFile(filename, buffer, 0644); err != nil {
		log.Fatal(err)
	}
	log.Printf("Captura armazenada em %s \n", filename)
}