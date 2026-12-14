package checks

import "testing"

func TestAnswerIn(t *testing.T) {
	head := "Example question (not scored):\r\nANSWER: <Type Answer Here>\r\nANSWER: Silver\r\nANSWER: Dusty\r\n" +
		"The scored question appears below.\r\n=====================\r\nWhat port?\r\n"
	for _, c := range []struct{ name, text, want string }{
		{"untouched file is unanswered, not Silver", head + "ANSWER: <Type Answer Here>\r\n", ""},
		{"answer typed in place of the blank", head + "ANSWER: 5925\r\n", "5925"},
		{"answer appended after the blank", head + "ANSWER: <Type Answer Here>\r\nanswer:  5925 \n", "5925"},
		{"last line wins", head + "ANSWER: 1\r\nANSWER: 2\r\n", "2"},
		{"old layout without a ruler", "Question\n\nANSWER: x\n", "x"},
	} {
		if got := answerIn(c.text); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestPolHas(t *testing.T) {
	pol := append([]byte("PReg\x01\x00\x00\x00"), polEntry(`Software\X`, "Other", 1)...)
	if polHas(pol, "NoAutoUpdate", 1) {
		t.Error("found an entry that is not there")
	}
	pol = append(pol, polEntry(auPol, "NoAutoUpdate", 0)...)
	if polHas(pol, "NoAutoUpdate", 1) {
		t.Error("an entry set to 0 was read as 1")
	}
	if pol = append(pol, polEntry(auPol, "NoAutoUpdate", 1)...); !polHas(pol, "NoAutoUpdate", 1) {
		t.Error("missed a second entry set to 1")
	}
}
