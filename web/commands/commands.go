// Author: Renatus Bernardo, Wolinet AI
package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&ImportMySQL{},
}
