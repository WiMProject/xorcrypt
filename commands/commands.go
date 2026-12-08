package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&Protect{},
	&Demo{},
	&Expire{},
	&Prune{},
	&WATest{},
}
