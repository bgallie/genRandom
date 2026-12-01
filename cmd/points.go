/*
Copyright © 2021 Billy G. Allie

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/adrg/sysfont"
	"github.com/fogleman/gg"
	"github.com/spf13/cobra"
)

var (
	geometry      string
	height        int64
	width         int64
	pCnt          string
	pixelCnt      int64
	outDir        string
	BORDER        = int64(40)
	DEFAULT_COLOR = "#0066ff"
)

// pointsCmd represents the points command
var pointsCmd = &cobra.Command{
	Use: "points",
	Short: `Generate an image of (pseudo-)random points coordinates in a rectangle of a
given size`,
	Run: func(cmd *cobra.Command, args []string) {
		generatePoints(args)
	},
}

func init() {
	rootCmd.AddCommand(pointsCmd)
	pointsCmd.Flags().StringVarP(&pCnt, "points", "p", "", `Count of X,Y coordinates to generate.  The point count
can be a number or a fraction such as "1/2", "2/3", or
"3/4".  If it is a fraction, then the number of points
generated is calculated by multiplying the number of
points in the given rectangle by the fraction.`)
	pointsCmd.Flags().Int64VarP(&height, "height", "y", 480, `Height of the rectangle in which to generate points.
`)
	pointsCmd.Flags().Int64VarP(&width, "width", "x", 640, `Width of the rectangle in which to generate points.
`)
	pointsCmd.Flags().StringVarP(&geometry, "geometry", "g", "", `The geometry of the rectangle in which to generate 
points expressed as WxH (eg. 640x480). If geometry is
present, it override the height and width options.`)
	pointsCmd.Flags().StringVarP(&outDir, "directory", "d", ".", "the output directory for the generated image.")
}

func generatePoints(args []string) {
	var err error
	initEngine(args)
	if len(geometry) > 0 {
		re := regexp.MustCompile(`([[:digit:]]+)x{1}?([[:digit:]]+)`)
		tokens := re.FindSubmatch([]byte(geometry))
		if len(tokens) != 3 {
			fmt.Fprintf(os.Stderr, "Option geometry has an incorrect format: %s\n", geometry)
			os.Exit(1)
		}
		width, err = strconv.ParseInt(string(tokens[1]), 10, 64)
		cobra.CheckErr(err)

		height, err = strconv.ParseInt(string(tokens[2]), 10, 64)
		cobra.CheckErr(err)
	}

	m := width * height
	if pCnt != "" {
		flds := strings.Split(pCnt, "/")
		if len(flds) == 1 {
			pixelCnt, err = strconv.ParseInt(pCnt, 10, 64)
			cobra.CheckErr(err)
		} else if len(flds) == 2 {
			a, err := strconv.ParseInt(flds[0], 10, 64)
			cobra.CheckErr(err)
			b, err := strconv.ParseInt(flds[1], 10, 64)
			cobra.CheckErr(err)
			pixelCnt = (m * a) / b
		} else {
			cobra.CheckErr(fmt.Sprintf("Incorrect initial count: [%s]\n", pCnt))
		}
	} else {
		pixelCnt = (m * 1) / 3
	}

	fName := getOutputFileName(".png")
	if fName == "" {
		for i := 0; i <= 1000; i++ {
			if i == 1000 {
				panic("Are you nuts creating 1000 files with the same geometry?")
			}
			fName = filepath.Join(outDir, fmt.Sprintf("g%dx%d.%03d.png", width, height, i))
			if _, err := os.Stat(fName); err != nil {
				break
			}
		}
	}
	finder := sysfont.NewFinder(nil)
	font := finder.Match("Times")
	if font == nil {
		// Match should always return a font. However, it is safer to check.
		fmt.Printf("Font '%s' not found\n", "Arial")
	}
	// fmt.Printf("Font '%s' found: %s\n", "Times", font.Name)
	dc := gg.NewContext(int(width+(BORDER*2)), int(height+(BORDER*2)))
	dc.SetRGB(0, 0, 0)
	dc.Clear()
	dc.SetHexColor(DEFAULT_COLOR)
	rWidth := BORDER*2 + width
	rHeight := BORDER*2 + height
	for i := range BORDER {
		// Draw left vertical border
		fx := float64(i) + 0.5
		fy := float64(i) + 0.5
		gx := float64(i) + 0.5
		gy := float64(rHeight-i) + 0.5
		dc.DrawLine(fx, fy, gx, gy)
		// Draw top horizontal border
		// fx = float64(i) + 0.5
		// fy = float64(i) + 0.5
		gx = float64(rWidth-i) + 0.5
		gy = float64(i) + 0.5
		dc.DrawLine(fx, fy, gx, gy)
		// Draw right vertical border
		fx = float64(rWidth-i) + 0.5
		// fy = float64(i) + 0.5
		// gx = float64(W-i) + 0.5
		gy = float64(rHeight-i) + 0.5
		dc.DrawLine(fx, fy, gx, gy)
		// Draw bottom horizontal border
		fx = float64(i) + 0.5
		fy = float64(rHeight-i) + 0.5
		// gx = float64(rWidth-i) + 0.5
		// gy = float64(rHeight-i) + 0.5
		dc.DrawLine(fx, fy, gx, gy)
	}
	dc.Stroke()
	dc.SetRGB(1, 1, 1)
	for i := 0; i < int(pixelCnt); i++ {
		x := rInt(int64(width))
		y := rInt(int64(height))
		x1 := int(x + BORDER)
		y1 := int(y + BORDER)
		dc.SetPixel(x1, y1)
	}
	fmt.Fprintf(os.Stderr, "Points Written: %d\n", pixelCnt)
	if err := dc.LoadFontFace(font.Filename, 20); err != nil {
		panic(err)
	}
	dc.DrawStringAnchored(fmt.Sprintf(" %s", filepath.Base(fName)), 0, 30, 0, 0)
	dc.DrawStringAnchored(fmt.Sprintf(" %s | %dX%d | %d (%s)", source, width, height, pixelCnt, pCnt), 0, float64(rHeight-10), 0, 0)
	if err := dc.SavePNG(fName); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", fmt.Errorf("saving the PNG file %s: %w", fName, err))
	}
}
