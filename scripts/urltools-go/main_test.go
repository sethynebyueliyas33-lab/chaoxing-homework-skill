package main

import (
	"reflect"
	"testing"
)

func TestMaskURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "mask basic",
			in:   "https://example.com/work?courseId=10&enc=secret123&classId=20",
			want: "https://example.com/work?courseId=10&enc=<masked>&classId=20",
		},
		{
			name: "mask standardEnc",
			in:   "https://example.com/work?standardEnc=stdsecret&enc=sec1&other=1",
			want: "https://example.com/work?standardEnc=<masked>&enc=<masked>&other=1",
		},
		{
			name: "mask no params unchanged",
			in:   "https://example.com/path/to/page?courseId=100&classId=200",
			want: "https://example.com/path/to/page?courseId=100&classId=200",
		},
		{
			name: "mask enc at end",
			in:   "https://example.com/work?courseId=10&enc=trailingSecret",
			want: "https://example.com/work?courseId=10&enc=<masked>",
		},
		{
			name: "mask keeps fragment and semicolon params",
			in:   "https://example.com/work?enc=secret123#section2",
			want: "https://example.com/work?enc=<masked>#section2",
		},
		{
			name: "mask stops at semicolon separator",
			in:   "https://example.com/work?standardEnc=stdsecret;courseId=10",
			want: "https://example.com/work?standardEnc=<masked>;courseId=10",
		},
		{
			name: "mask is case-insensitive, keeps key spelling",
			in:   "https://example.com/work?ENC=secret123&StandardEnc=stdsecret&courseId=10",
			want: "https://example.com/work?ENC=<masked>&StandardEnc=<masked>&courseId=10",
		},
		{
			name: "mask leaves keys merely ending in enc alone",
			in:   "https://example.com/work?xenc=keepme&myenc=keep2&enc=secret123",
			want: "https://example.com/work?xenc=keepme&myenc=keep2&enc=<masked>",
		},
		{
			name: "mask multiple occurrences and empty enc",
			in:   "https://example.com/work?enc=first&standardEnc=second&enc=",
			want: "https://example.com/work?enc=<masked>&standardEnc=<masked>&enc=<masked>",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := maskURL(tc.in)
			if got != tc.want {
				t.Errorf("maskURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseIDs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want [][2]string
	}{
		{
			name: "ids all present with enc masked",
			in:   "https://example.com/do?standardEnc=s999&answerId=44&workId=33&enc=e888&classId=22&courseId=11",
			want: [][2]string{
				{"courseId", "11"},
				{"classId", "22"},
				{"workId", "33"},
				{"answerId", "44"},
				{"enc", "<masked>"},
				{"standardEnc", "<masked>"},
			},
		},
		{
			name: "ids partial",
			in:   "https://example.com/view?workId=303&courseId=101",
			want: [][2]string{
				{"courseId", "101"},
				{"workId", "303"},
			},
		},
		{
			name: "ids none",
			in:   "https://example.com/index?foo=bar&baz=qux",
			want: nil,
		},
		{
			name: "ids first-occurrence wins",
			in:   "https://example.com/page?courseId=first&classId=c1&courseId=second&classId=c2",
			want: [][2]string{
				{"courseId", "first"},
				{"classId", "c1"},
			},
		},
		{
			name: "ids value stops at fragment and semicolon, next param still parsed",
			in:   "https://example.com/page?courseId=101#top&workId=303;classId=22",
			want: [][2]string{
				{"courseId", "101"},
				{"classId", "22"},
				{"workId", "303"},
			},
		},
		{
			name: "ids keys are case-insensitive like mask, xenc ignored",
			in:   "https://example.com/page?CourseId=101&ENC=secret&xenc=keep&CLASSID=22",
			want: [][2]string{
				{"courseId", "101"},
				{"classId", "22"},
				{"enc", "<masked>"},
			},
		},
		{
			name: "ids semicolon and fragment boundaries like mask",
			in:   "https://example.com/page?enc=secret;courseId=101#classId=22",
			want: [][2]string{
				{"courseId", "101"},
				{"classId", "22"},
				{"enc", "<masked>"},
			},
		},
		{
			name: "ids value stops at &",
			in:   "https://example.com/page?courseId=abc123&extra=ignore&answerId=xyz789&tail=0",
			want: [][2]string{
				{"courseId", "abc123"},
				{"answerId", "xyz789"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseIDs(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseIDs(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
