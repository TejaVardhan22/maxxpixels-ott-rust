package decision

import (
	"fmt"
	"strings"
	"time"

	"adsserver-go/internal/repository"
)

func GenerateVASTXML(c repository.Campaign, cr repository.Creative, impURL, clickURL string) string {
	durationStr := formatDuration(cr.Duration)
	
	// Escape XML strings
	title := escapeXML(c.Name)
	assetURL := escapeXML(cr.AssetURL)
	impURL = escapeXML(impURL)
	clickURL = escapeXML(clickURL)

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<VAST version="4.2" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <Ad id="%s">
    <InLine>
      <AdSystem version="1.0">Antigravity AdServer</AdSystem>
      <AdTitle>%s</AdTitle>
      <Description>VAST Video Advertisement</Description>
      <Impression>
        <![CDATA[%s]]>
      </Impression>
      <Creatives>
        <Creative id="%s" sequence="1">
          <Linear>
            <Duration>%s</Duration>
            <TrackingEvents>
              <Tracking event="start"><![CDATA[%s&event=start]]></Tracking>
              <Tracking event="firstQuartile"><![CDATA[%s&event=firstQuartile]]></Tracking>
              <Tracking event="midpoint"><![CDATA[%s&event=midpoint]]></Tracking>
              <Tracking event="thirdQuartile"><![CDATA[%s&event=thirdQuartile]]></Tracking>
              <Tracking event="complete"><![CDATA[%s&event=complete]]></Tracking>
              <Tracking event="mute"><![CDATA[%s&event=mute]]></Tracking>
              <Tracking event="unmute"><![CDATA[%s&event=unmute]]></Tracking>
              <Tracking event="pause"><![CDATA[%s&event=pause]]></Tracking>
              <Tracking event="resume"><![CDATA[%s&event=resume]]></Tracking>
              <Tracking event="skip"><![CDATA[%s&event=skip]]></Tracking>
            </TrackingEvents>
            <VideoClicks>
              <ClickThrough>
                <![CDATA[%s]]>
              </ClickThrough>
            </VideoClicks>
            <MediaFiles>
              <MediaFile id="media_%s" delivery="progressive" type="%s" width="%d" height="%d" bitrate="800" scalable="true" maintainAspectRatio="true">
                <![CDATA[%s]]>
              </MediaFile>
            </MediaFiles>
          </Linear>
        </Creative>
      </Creatives>
    </InLine>
  </Ad>
</VAST>`,
		cr.ID, title, impURL, cr.ID, durationStr,
		impURL, impURL, impURL, impURL, impURL, impURL, impURL, impURL, impURL, impURL,
		clickURL, cr.ID, getMimeType(cr.MimeType), getIntVal(cr.Width, 640), getIntVal(cr.Height, 360), assetURL,
	)
}

func formatDuration(durationSecs *int) string {
	d := 15
	if durationSecs != nil {
		d = *durationSecs
	}
	t := time.Duration(d) * time.Second
	h := t / time.Hour
	t -= h * time.Hour
	m := t / time.Minute
	t -= m * time.Minute
	s := t / time.Second
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func getMimeType(mime *string) string {
	if mime != nil && *mime != "" {
		return *mime
	}
	return "video/mp4"
}

func getIntVal(val *int, defaultVal int) int {
	if val != nil {
		return *val
	}
	return defaultVal
}

func escapeXML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	return s
}
