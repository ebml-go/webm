// Copyright 2011 The ebml-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package webm

import (
	"errors"
	"io"
	"time"

	"github.com/ebml-go/ebml"
)

type TrackType uint8 // ffmpeg define this in 8 bits(uint8 in Go)

const (
	TrackTypeNone     TrackType = 0x0
	TrackTypeVideo    TrackType = 0x1
	TrackTypeAudio    TrackType = 0x2
	TrackTypeComplex  TrackType = 0x3
	TrackTypeLogo     TrackType = 0x10
	TrackTypeSubtitle TrackType = 0x11
	TrackTypeButtons  TrackType = 0x12
	TrackTypeControl  TrackType = 0x20
	TrackTypeMetadata TrackType = 0x21
)

type WebM struct {
	Header  `ebml:"1a45dfa3"`
	Segment `ebml:"18538067"`
}

func (w *WebM) FindFirstVideoTrack() *TrackEntry {
	t := w.Segment.Tracks.TrackEntry
	for i, l := 0, len(t); i < l; i++ {
		if t[i].IsVideo() {
			return &t[i]
		}
	}
	return nil
}

func (w *WebM) FindFirstAudioTrack() *TrackEntry {
	t := w.Segment.Tracks.TrackEntry
	for i, l := 0, len(t); i < l; i++ {
		if t[i].IsAudio() {
			return &t[i]
		}
	}
	return nil
}

type Header struct {
	EBMLVersion        uint   `ebml:"4286" ebmldef:"1"`
	EBMLReadVersion    uint   `ebml:"42f7" ebmldef:"1"`
	EBMLMaxIDLength    uint   `ebml:"42f2" ebmldef:"4"`
	EBMLMaxSizeLength  uint   `ebml:"42f3" ebmldef:"8"`
	DocType            string `ebml:"4282"`
	DocTypeVersion     uint   `ebml:"4287" ebmldef:"1"`
	DocTypeReadVersion uint   `ebml:"4285" ebmldef:"1"`
}

type Segment struct {
	cluster            []Cluster `ebml:"1F43B675" ebmlstop:"1"`
	SeekHead           `ebml:"114D9B74" ebmlstop:"1"`
	SegmentInformation `ebml:"1549A966"`
	Tracks             `ebml:"1654AE6B"`
	Cues               `ebml:"1C53BB6B"`
}

type Tracks struct {
	TrackEntry []TrackEntry `ebml:"AE"`
}

type TrackEntry struct {
	TrackNumber     uint   `ebml:"D7"`
	TrackUID        uint64 `ebml:"73C5"`
	TrackType       uint   `ebml:"83"`
	FlagEnabled     uint   `ebml:"B9" ebmldef:"1"`
	FlagDefault     uint   `ebml:"88" ebmldef:"1"`
	FlagForced      uint   `ebml:"55AA" ebmldef:"0"`
	FlagLacing      uint   `ebml:"9C" ebmldef:"1"`
	DefaultDuration uint64 `ebml:"23E383"`
	Name            string `ebml:"536E"`
	Language        string `ebml:"22B59C" ebmldef:"eng"`
	CodecID         string `ebml:"86"`
	CodecPrivate    []byte `ebml:"63A2"`
	CodecName       string `ebml:"258688"`
	Video           `ebml:"E0"`
	Audio           `ebml:"E1"`

	ContentEncodings `ebml:"6D80"`
}

type ContentEncodings struct {
	ContentEncoding []ContentEncoding `ebml:"6240"`
}

type ContentEncoding struct {
	ContentEncodingOrder uint `ebml:"5031" ebmldef:"0"`
	ContentEncodingScope uint `ebml:"5032" ebmldef:"1"`
	ContentEncodingType  uint `ebml:"5033" ebmldef:"0"`
	ContentCompression   `ebml:"5034"`
}

type ContentCompression struct {
	ContentCompAlgo     uint   `ebml:"4254" ebmldef:"0"`
	ContentCompSettings []byte `ebml:"4255"`
}

func (t *TrackEntry) GetDefaultDuration() time.Duration {
	return time.Duration(t.DefaultDuration)
}

func (t *TrackEntry) strippedHeader() []byte {
	if len(t.ContentEncoding) != 1 {
		return nil
	}
	e := &t.ContentEncoding[0]
	if e.ContentEncodingType != 0 || e.ContentEncodingScope&1 == 0 || e.ContentCompAlgo != 3 {
		return nil
	}
	return e.ContentCompSettings
}

func (t *TrackEntry) IsVideo() bool {
	return TrackType(t.TrackType) == TrackTypeVideo
}

func (t *TrackEntry) IsAudio() bool {
	return TrackType(t.TrackType) == TrackTypeAudio
}

func (t *TrackEntry) IsSubtitle() bool {
	return TrackType(t.TrackType) == TrackTypeSubtitle
}

type Video struct {
	FlagInterlaced  uint  `ebml:"9A" ebmldef:"0"`
	StereoMode      uint  `ebml:"53B8" ebmldef:"0"`
	PixelWidth      uint  `ebml:"B0"`
	PixelHeight     uint  `ebml:"BA"`
	PixelCropBottom uint  `ebml:"54AA" ebmldef:"0"`
	PixelCropTop    uint  `ebml:"54BB" ebmldef:"0"`
	PixelCropLeft   uint  `ebml:"54CC" ebmldef:"0"`
	PixelCropRight  uint  `ebml:"54DD" ebmldef:"0"`
	DisplayWidth    uint  `ebml:"54B0" ebmldeflink:"PixelWidth"`
	DisplayHeight   uint  `ebml:"54BA" ebmldeflink:"PixelHeight"`
	DisplayUnit     uint  `ebml:"54B2" ebmldef:"0"`
	AspectRatioType uint  `ebml:"54B3" ebmldef:"0"`
    Color           Color `ebml:"55B0"`
}

type Color struct {
	MatrixCoefficients      uint `ebml:"55B1" ebmldef:"2"`
	BitsPerChannel          uint `ebml:"55B2" ebmldef:"0"`
	ChromaSubsamplingHorz   uint `ebml:"55B3" ebmldef:"1"`
	ChromaSubsamplingVert   uint `ebml:"55B4" ebmldef:"1"`
	ChromaSitingHorz        uint `ebml:"55B7" ebmldef:"0"`
	ChromaSitingVert        uint `ebml:"55B8" ebmldef:"0"`
	Range                   uint `ebml:"55B9" ebmldef:"0"`
	TransferCharacteristics uint `ebml:"55BA" ebmldef:"2"`
	Primaries               uint `ebml:"55BB" ebmldef:"2"`
}

type Audio struct {
	SamplingFrequency       float64 `ebml:"B5" ebmldef:"8000.0"`
	OutputSamplingFrequency float64 `ebml:"78B5" ebmldeflink:"SamplingFrequency"`
	Channels                uint    `ebml:"9F" ebmldef:"1"`
	BitDepth                uint    `ebml:"6264"`
}

type SeekHead struct {
	Seek []Seek `ebml:"4DBB"`
}

type Seek struct {
	SeekID       []byte `ebml:"53AB"`
	SeekPosition int64  `ebml:"53AC"`
}

type SegmentInformation struct {
	TimecodeScale uint    `ebml:"2AD7B1" ebmldef:"1000000"`
	Duration      float64 `ebml:"4489"`
	DateUTC       []byte  `ebml:"4461"`
	MuxingApp     string  `ebml:"4D80"`
	WritingApp    string  `ebml:"5741"`
}

// return duration in seconds
func (s *SegmentInformation) GetDuration() time.Duration {
	return time.Second * time.Duration(
		s.Duration*float64(s.TimecodeScale)/1000000000)
}

// return duration in milliseconds
func (s *SegmentInformation) GetDurationMs() time.Duration {
	return time.Millisecond * time.Duration(
		s.Duration*float64(s.TimecodeScale)/1000000)
}

type Cluster struct {
	simpleBlock []byte     `ebml:"A3" ebmlstop:"1"`
	Timecode    uint       `ebml:"E7"`
	PrevSize    uint       `ebml:"AB"`
	Position    uint       `ebml:"A7"`
	BlockGroup  BlockGroup `ebml:"A0" ebmlstop:"1"`
}

type BlockGroup struct {
	Block          []byte   `ebml:"A1"`
	BlockDuration  uint     `ebml:"9B"`
	ReferenceBlock int      `ebml:"FB"`
	CodecState     []byte   `ebml:"A4"`
	Slices         []Slices `ebml:"8E"`
}

type Slices struct {
	TimeSlice []TimeSlice `ebml:"E8"`
}

type TimeSlice struct {
	LaceNumber uint `ebml:"CC" ebmldef:"0"`
}

type Cues struct {
	CuePoint []CuePoint `ebml:"BB"`
}

type CuePoint struct {
	CueTime           int64               `ebml:"B3"`
	CueTrackPositions []CueTrackPositions `ebml:"B7"`
}

type CueTrackPositions struct {
	CueTrack           uint  `ebml:"F7"`
	CueClusterPosition int64 `ebml:"F1"`
	CueBlockNumber     uint  `ebml:"5378" ebmldef:"1"`
}

func Parse(r io.ReadSeeker, m *WebM) (wr *Reader, err error) {
	var e *ebml.Element
	e, err = ebml.RootElement(r)
	if err == nil {
		err = e.Unmarshal(m)
		dt := m.Header.DocType
		if dt != "webm" && dt != "webm\000" && dt != "matroska" {
			err = errors.New("Not a WebM or matroska file")
		}
		if err != nil && err.Error() == "Reached payload" {
			segment := err.(ebml.ReachedPayloadError).Element
			sh, _ := segment.Next()
			sh.Unmarshal(&m.SeekHead)
			pos := m.cuesPosition()
			if pos > 0 {
				curr, _ := segment.Seek(0, 1)
				segment.Seek(pos+sh.Offset, 0)
				ce, _ := segment.Next()
				ce.Unmarshal(&m.Segment.Cues)
				segment.Seek(curr, 0)
			}
			segment.Unmarshal(&m.Segment)
			payload := err.(ebml.ReachedPayloadError).Element
			wr = newReader(payload, &m.Segment, sh.Offset)
			err = nil
		}
	}
	return
}

func (m *WebM) cuesPosition() int64 {
	s := m.Segment.SeekHead.Seek
	for i, l := 0, len(s); i < l; i++ {
		if s[i].SeekID[0] == 0x1c {
			return s[i].SeekPosition
		}
	}
	return -1
}
