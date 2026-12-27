package com.echobox.app

import com.echobox.app.core.designsystem.EchoBoxTokenSpec
import com.echobox.app.core.network.ErrorResponse
import com.echobox.app.data.HealthResponse
import com.echobox.app.feature.notes.data.CreateNoteRequestDto
import com.echobox.app.feature.notes.data.NoteDto
import com.echobox.app.feature.notes.data.NotesListResponseDto
import com.echobox.app.feature.notes.data.UpdateNoteRequestDto
import com.echobox.app.feature.notes.data.toDomain
import com.echobox.app.feature.notes.domain.NoteStatus
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

/**
 * 工程自动化守卫测试（Guard Tests）：
 * 随常规单测自动运行，防止多语言缺失、跨端契约漂移、设计 Token 不一致与分层越权引用。
 */
class GuardStandardsTest {
    /**
     * 守卫 1：校验默认中文 strings.xml 与英文 strings.xml 的 <string name="..."> key 集合完全对称。
     */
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

    /**
     * 守卫 2：使用前后端共享的 health_ok.json 样本校验客户端反序列化模型是否一致。
     */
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

    /**
     * 守卫 2b：使用前后端共享的 note_*.json 样本校验 Note 契约 DTO 反序列化与 Domain 映射一致。
     */
    @Test
    fun `shared note contract fixtures deserialize cleanly`() {
        val strictJson = Json { ignoreUnknownKeys = false }

        val createReqFile = locateFile(
            "contracts/fixtures/note_create_request.json",
            "../contracts/fixtures/note_create_request.json",
            "../../contracts/fixtures/note_create_request.json",
        )
        val createReq = strictJson.decodeFromString<CreateNoteRequestDto>(createReqFile.readText())
        assertTrue(createReq.content.isNotBlank())

        val noteFile = locateFile(
            "contracts/fixtures/note_ok.json",
            "../contracts/fixtures/note_ok.json",
            "../../contracts/fixtures/note_ok.json",
        )
        val noteDto = strictJson.decodeFromString<NoteDto>(noteFile.readText())
        val noteDomain = noteDto.toDomain()
        assertEquals(noteDto.id, noteDomain.id)
        assertEquals(noteDto.content, noteDomain.content)
        assertEquals(noteDto.createdAt, noteDomain.createdAt)
        assertEquals(noteDto.updatedAt, noteDomain.updatedAt)

        val listFile = locateFile(
            "contracts/fixtures/notes_list_ok.json",
            "../contracts/fixtures/notes_list_ok.json",
            "../../contracts/fixtures/notes_list_ok.json",
        )
        val listDto = strictJson.decodeFromString<NotesListResponseDto>(listFile.readText())
        assertEquals(2, listDto.items.size)
        assertEquals(listDto.items.first().toDomain().id, listDto.items.first().id)

        val idempotentReqFile = locateFile(
            "contracts/fixtures/note_create_idempotent_request.json",
            "../contracts/fixtures/note_create_idempotent_request.json",
            "../../contracts/fixtures/note_create_idempotent_request.json",
        )
        val idempotentReq = strictJson.decodeFromString<CreateNoteRequestDto>(idempotentReqFile.readText())
        assertTrue(idempotentReq.content.isNotBlank())
        assertEquals("550e8400-e29b-41d4-a716-446655440000", idempotentReq.clientId)

        val idempotentOkFile = locateFile(
            "contracts/fixtures/note_idempotent_ok.json",
            "../contracts/fixtures/note_idempotent_ok.json",
            "../../contracts/fixtures/note_idempotent_ok.json",
        )
        val idempotentDto = strictJson.decodeFromString<NoteDto>(idempotentOkFile.readText())
        val idempotentDomain = idempotentDto.toDomain()
        assertEquals("550e8400-e29b-41d4-a716-446655440000", idempotentDomain.clientId)
        assertEquals(com.echobox.app.feature.notes.domain.SyncStatus.SYNCED, idempotentDomain.syncStatus)

        val updateReqFile = locateFile(
            "contracts/fixtures/note_update_request.json",
            "../contracts/fixtures/note_update_request.json",
            "../../contracts/fixtures/note_update_request.json",
        )
        val updateReq = strictJson.decodeFromString<UpdateNoteRequestDto>(updateReqFile.readText())
        assertEquals("ARCHIVED", updateReq.status)
        assertEquals(true, updateReq.pinned)
        assertEquals(listOf("sqlite", "fts5"), updateReq.tags)

        val searchOkFile = locateFile(
            "contracts/fixtures/notes_search_ok.json",
            "../contracts/fixtures/notes_search_ok.json",
            "../../contracts/fixtures/notes_search_ok.json",
        )
        val searchOk = strictJson.decodeFromString<NotesListResponseDto>(searchOkFile.readText())
        assertEquals(1, searchOk.items.size)
        val searchDomain = searchOk.items.first().toDomain()
        assertEquals(NoteStatus.INBOX, searchDomain.status)
        assertTrue(searchDomain.pinned)
        assertEquals(listOf("sqlite", "fts5"), searchDomain.tags)
    }

    /**
     * 守卫 2c：使用前后端共享的 error_bad_request.json 样本校验统一错误信封 DTO。
     */
    @Test
    fun `shared error_bad_request contract fixture deserializes cleanly`() {
        val strictJson = Json { ignoreUnknownKeys = false }
        val errorFile = locateFile(
            "contracts/fixtures/error_bad_request.json",
            "../contracts/fixtures/error_bad_request.json",
            "../../contracts/fixtures/error_bad_request.json",
        )
        val parsed = strictJson.decodeFromString<ErrorResponse>(errorFile.readText())
        assertEquals("INVALID_ARGUMENT", parsed.code)
        assertTrue(parsed.message.isNotBlank())
        assertEquals("req_01", parsed.requestId)
    }

    /**
     * 守卫 3：校验客户端 EchoBoxTokenSpec 的色板、间距、圆角、字号与 contracts/client/design-tokens.json 逐项一致。
     */
    @Test
    fun `design tokens match shared contracts client design-tokens json`() {
        val tokensFile = locateFile(
            "contracts/client/design-tokens.json",
            "../contracts/client/design-tokens.json",
            "../../contracts/client/design-tokens.json",
        )
        val root = Json.parseToJsonElement(tokensFile.readText()).jsonObject

        val colorObj = root.getValue("color").jsonObject
        val expectedLightColors = extractTokenStrings(colorObj.getValue("light").jsonObject)
        val expectedDarkColors = extractTokenStrings(colorObj.getValue("dark").jsonObject)
        val expectedSpacing = extractDimensionTokens(root.getValue("spacing").jsonObject, suffix = "dp")
        val expectedRadius = extractDimensionTokens(root.getValue("radius").jsonObject, suffix = "dp")
        val expectedTypography = extractTypographyTokens(root.getValue("typography").jsonObject)

        assertEquals("lightColors mismatch", expectedLightColors, EchoBoxTokenSpec.lightColors)
        assertEquals("darkColors mismatch", expectedDarkColors, EchoBoxTokenSpec.darkColors)
        assertEquals("spacingDp mismatch", expectedSpacing, EchoBoxTokenSpec.spacingDp)
        assertEquals("radiusDp mismatch", expectedRadius, EchoBoxTokenSpec.radiusDp)
        assertEquals("typographySp mismatch", expectedTypography, EchoBoxTokenSpec.typographySp)
    }

    /**
     * 守卫 4：静态扫描源码 import 语句，确保架构分层隔离边界不被破坏
     * （例如 ui 层不能直接依赖网络库/数据库，domain 层不能依赖 Android SDK）。
     */
    @Test
    fun `architecture layer import boundaries are respected`() {
        val sourceRoot = locateFile(
            "src/main/java/com/echobox/app",
            "app/src/main/java/com/echobox/app",
        )
        val forbiddenRules = listOf(
            "/ui/" to listOf("okhttp3.", "androidx.room.", "retrofit2."),
            "/domain/" to listOf("android.", "androidx.", "okhttp3."),
            "/core/designsystem/" to listOf("okhttp3.", "androidx.room."),
        )

        val violations = mutableListOf<String>()
        sourceRoot.walkTopDown()
            .filter { it.isFile && it.extension == "kt" }
            .forEach { file ->
                val normalizedPath = "/${file.invariantSeparatorsPath}/"
                val imports = file.readLines()
                    .map { it.trim() }
                    .filter { it.startsWith("import ") }
                    .map { it.removePrefix("import ").trim() }

                for ((layerSegment, forbiddenPrefixes) in forbiddenRules) {
                    if (normalizedPath.contains(layerSegment)) {
                        for (imp in imports) {
                            if (forbiddenPrefixes.any { imp.startsWith(it) }) {
                                violations.add("${file.invariantSeparatorsPath}: forbidden import '$imp' in layer '$layerSegment'")
                            }
                        }
                    }
                }
            }

        assertTrue(
            "Architecture layer import violations found:\n${violations.joinToString("\n")}",
            violations.isEmpty(),
        )
    }

    private fun extractTokenStrings(group: JsonObject): Map<String, String> =
        group.entries
            .filterNot { it.key.startsWith("$") }
            .associate { (key, value) ->
                key to value.jsonObject.getValue("\$value").jsonPrimitive.content
            }

    private fun extractDimensionTokens(group: JsonObject, suffix: String): Map<String, Int> =
        extractTokenStrings(group).mapValues { (key, raw) ->
            require(raw.endsWith(suffix)) { "Token '$key' must end with '$suffix', got '$raw'" }
            raw.removeSuffix(suffix).toInt()
        }

    private fun extractTypographyTokens(group: JsonObject): Map<String, Pair<Int, Int>> =
        group.entries
            .filterNot { it.key.startsWith("$") }
            .associate { (key, value) ->
                val obj = value.jsonObject
                val fontSizeRaw = obj.getValue("fontSize").jsonObject.getValue("\$value").jsonPrimitive.content
                val lineHeightRaw = obj.getValue("lineHeight").jsonObject.getValue("\$value").jsonPrimitive.content
                require(fontSizeRaw.endsWith("sp")) { "Typography '$key.fontSize' must end with 'sp', got '$fontSizeRaw'" }
                require(lineHeightRaw.endsWith("sp")) { "Typography '$key.lineHeight' must end with 'sp', got '$lineHeightRaw'" }
                key to (fontSizeRaw.removeSuffix("sp").toInt() to lineHeightRaw.removeSuffix("sp").toInt())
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
