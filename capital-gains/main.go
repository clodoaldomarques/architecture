package main

import (
	"capital-gains/internal/domain/stocks"
	"capital-gains/internal/infra/files"
	"fmt"

	"github.com/spf13/cobra"
)

func main() {
	var pathFile string

	var cmd = &cobra.Command{
		Use:   "capital-gains",
		Short: "process entries stocks",
		Run: func(cmd *cobra.Command, args []string) {
			if pathFile == "" {
				fmt.Println("json file path is required")
				return
			}

			entries, err := files.ReadLine(pathFile)
			if err != nil {
				fmt.Println(err)
				return
			}

			rates := make([][]stocks.Rate, 0)
			for _, e := range entries {
				r, err := stocks.Calculate(e)
				if err != nil {
					fmt.Println(err)
					return
				}
				rates = append(rates, r)
			}

			if err = files.Write(files.GenerateProcessedName(pathFile), rates); err != nil {
				fmt.Println(err)
				return
			}
		},
	}

	cmd.Flags().StringVarP(&pathFile, "file", "f", "", "json file")
	cmd.Execute()

}
