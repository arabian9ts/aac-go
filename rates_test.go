package aac_test

import (
	"math"
	"testing"

	aac "github.com/arabian9ts/aac-go"
)

// TestEncoderRoundTripEveryRate encodes at every AAC sampling frequency,
// with long windows (tones) and short ones (a click halfway through), with
// and without TNS, and checks the decoder reads the stream back at the same
// rate and close to the source.
func TestEncoderRoundTripEveryRate(t *testing.T) {
	rates := []int{96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350}
	for _, rate := range rates {
		for _, tns := range []bool{false, true} {
			samples := rate / 2
			pcm := make([]int16, samples)
			for i := range pcm {
				ts := float64(i) / float64(rate)
				v := 0.4*math.Sin(2*math.Pi*300*ts) + 0.25*math.Sin(2*math.Pi*float64(rate)/10*ts)
				if i >= samples/2 && i < samples/2+rate/200 {
					v += 0.3 * math.Sin(2*math.Pi*float64(rate)/5*ts) // a click: short windows
				}
				pcm[i] = int16(v * 20000)
			}
			enc, err := aac.NewEncoder(aac.Config{SampleRate: rate, Channels: 1, Quality: 0.6, EnableTNS: tns})
			if err != nil {
				t.Fatalf("%d Hz: %v", rate, err)
			}
			data, err := enc.Encode(pcm)
			if err != nil {
				t.Fatalf("%d Hz: Encode: %v", rate, err)
			}
			tail, err := enc.Flush()
			if err != nil {
				t.Fatalf("%d Hz: Flush: %v", rate, err)
			}
			data = append(data, tail...)
			dec, err := aac.NewDecoder()
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := dec.Decode(data)
			if err != nil {
				t.Fatalf("%d Hz tns=%v: Decode: %v", rate, tns, err)
			}
			if dec.SampleRate() != rate {
				t.Fatalf("%d Hz: decoder read %d Hz", rate, dec.SampleRate())
			}
			snr := delaySNR(pcm, decoded, aac.SamplesPerFrame)
			t.Logf("%d Hz tns=%v: %d bytes, %.1f dB", rate, tns, len(data), snr)
			if snr < 30 {
				t.Fatalf("%d Hz tns=%v: SNR %.1f dB", rate, tns, snr)
			}
		}
	}
}
