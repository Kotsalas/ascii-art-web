package cmd

import "strings"

const Reset = "\033[0m"

func GetColorValue(color string) string {
	if strings.HasPrefix(color, "\033[38;2;") {
		return color
	} else {
		switch color {
		case "red":
			return "\033[31m"
		case "green":
			return "\033[32m"
		case "yellow":
			return "\033[33m"
		case "blue":
			return "\033[34m"
		case "magenta":
			return "\033[35m"
		case "cyan":
			return "\033[36m"
		case "orange":
			return "\033[38;2;255;165;0m"
		case "purple":
			return "\033[38;2;128;0;128m"
		case "brown":
			return "\033[38;2;165;42;42m"
		case "gray":
			return "\033[38;2;128;128;128m"
		case "pink":
			return "\033[38;2;255;192;203m"
		case "lime":
			return "\033[38;2;0;255;0m"
		case "teal":
			return "\033[38;2;0;128;128m"
		case "indigo":
			return "\033[38;2;75;0;130m"
		case "violet":
			return "\033[38;2;128;0;128m"
		case "lavender":
			return "\033[38;2;176;196;222m"
		case "maroon":
			return "\033[38;2;128;0;0m"
		case "navy":
			return "\033[38;2;0;0;128m"
		case "olive":
			return "\033[38;2;128;128;0m"
		case "peach":
			return "\033[38;2;255;218;185m"
		case "plum":
			return "\033[38;2;147;112;219m"
		case "salmon":
			return "\033[38;2;250;128;114m"
		case "tan":
			return "\033[38;2;210;180;140m"
		case "turquoise":
			return "\033[38;2;64;224;208m"
		case "wheat":
			return "\033[38;2;245;245;220m"
		case "whitesmoke":
			return "\033[38;2;245;245;245m"
		case "black":
			return "\033[30m"
		case "white":
			return "\033[37m"
		case "silver":
			return "\033[38;2;192;192;192m"
		case "gold":
			return "\033[38;2;255;215;0m"
		case "bronze":
			return "\033[38;2;205;127;50m"
		case "none":
			return "\033[0m"
		default:
			return ""
		}
	}
}
