module example.com/standalone

go 1.27.0

require github.com/roborobs1023/ui-library v0.0.0

require (
	github.com/a-h/templ v0.3.1118 // indirect
	github.com/tuckeritsolutions/icons v1.0.3 // indirect
)

replace github.com/roborobs1023/ui-library => ../..
