package com.echobox.app

import com.echobox.app.data.HealthResponse
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

class GuardStandardsTest {
    @Test
    fun `values and values-en strings xml have identical key sets`() {
        val zhFile = locateFile("src/main/res/values/strings.xml", "app/src/main/res/values/strings.xml")
        val enFile = locateFile("src/main/res/values-en/strings.xml", "app/src/main/res/values-en/strings.xml")

        val zhKeys = extractStringKeys(zhFile)
        val enKeys = extractStringKeys(enFile)

        assertTrue("values/strings.xml must not be empty", zhKeys.isNotEmpty())
        assertEquals(
            "i18n key mismatch between values/strings.xml and values-en/strings.xml",
            zhKeys,
            enKeys,
        )
    }

    @Test
    fun `shared health_ok contract fixture deserializes cleanly`() {
        val fixtureFile = locateFile(
            "contracts/fixtures/health_ok.json",
            "../contracts/fixtures/health_ok.json",
            "../../contracts/fixtures/health_ok.json",
        )
        val parsed = Json.decodeFromString<HealthResponse>(fixtureFile.readText())
        assertEquals("ok", parsed.status)
        assertTrue(parsed.service.isNotBlank())
        assertTrue(parsed.version.isNotBlank())
        assertTrue(parsed.timestamp.isNotBlank())
    }

    private fun extractStringKeys(xmlFile: File): Set<String> {
        val doc = DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(xmlFile)
        val nodes = doc.getElementsByTagName("string")
        val keys = linkedSetOf<String>()
        for (i in 0 until nodes.length) {
            val nameAttr = nodes.item(i).attributes?.getNamedItem("name")?.nodeValue
            if (!nameAttr.isNullOrBlank()) {
                keys.add(nameAttr)
            }
        }
        return keys
    }

    private fun locateFile(vararg candidates: String): File {
        var dir: File? = File(".").canonicalFile
        while (dir != null) {
            for (rel in candidates) {
                val f = File(dir, rel)
                if (f.exists()) {
                    return f
                }
            }
            dir = dir.parentFile
        }
        error("Could not locate any of ${candidates.toList()} from ${File(".").canonicalPath}")
    }
}
