// Copyright 2025 The Root Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"math/big"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {
	input := big.NewFloat(3)
	input.SetPrec(32 * 1024)
	root := big.NewFloat(0)
	root.SetPrec(32 * 1024)
	root.Sqrt(input)
	str := root.Text('f', 32*1024)
	fmt.Println(str)

	var values plotter.Values
	found := false
	for _, value := range []byte(str) {
		if found {
			values = append(values, float64(value-'0'))
		} else if value == '.' {
			found = true
		}
	}
	p := plot.New()
	p.Title.Text = "histogram plot"

	hist, err := plotter.NewHist(values, 256)
	if err != nil {
		panic(err)
	}
	p.Add(hist)

	if err := p.Save(8*vg.Inch, 8*vg.Inch, "histogram.png"); err != nil {
		panic(err)
	}
}
