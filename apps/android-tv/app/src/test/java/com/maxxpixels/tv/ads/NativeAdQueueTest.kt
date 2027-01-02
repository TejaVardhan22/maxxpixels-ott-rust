package com.maxxpixels.tv.ads

import com.maxxpixels.shared.ads.parseAdBreaks
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import org.junit.Assert.*
import org.junit.Test

class NativeAdQueueTest {
    private fun queue(json: String) = parseAdBreaks(Json.parseToJsonElement(json).jsonObject)

    @Test fun adFreeAndStitchedSessionsDoNotInsertClientAds() {
        assertTrue(queue("""{"showAds":false,"vastTagUrl":"https://example.com/pre"}""").isEmpty())
        assertTrue(queue("""{"show_ads":true,"server_side_ads":true,"vast_tag_url":"https://example.com/pre"}""").isEmpty())
    }

    @Test fun preservesConfiguredBreaksAndOrderedFallbacks() {
        val breaks = queue("""{
            "showAds":true,"adQueue":{
                "pre_roll":[{"vast_tag_urls":["https://example.com/first","https://example.com/second"],"tag_url":"https://example.com/first"}],
                "mid_roll":[{"video_url":"https://example.com/ad.mp4","time_markers":[300,120,120],"campaign_id":10,"skip_after":5}],
                "post_roll":[{"tag_url":"https://example.com/post"}]
            }
        }""")
        assertEquals(listOf("pre", "mid", "mid", "post"), breaks.map { it.placement })
        assertEquals(listOf(0L, 120L, 300L, Long.MAX_VALUE), breaks.map { it.at })
        assertEquals(listOf("https://example.com/first", "https://example.com/second"), breaks.first().tags)
        assertNull(breaks.first().skipAfter)
        assertEquals(5, breaks[1].skipAfter)
        assertEquals(10L, breaks[1].campaignId)
    }

    @Test fun rejectsInsecureSourcesAndSupportsLegacyVastTag() {
        assertTrue(queue("""{"showAds":true,"vastTagUrl":"http://example.com/pre"}""").isEmpty())
        assertEquals(listOf("https://example.com/pre"), queue("""{"show_ads":true,"vast_tag_url":"https://example.com/pre"}""").single().tags)
    }
}
