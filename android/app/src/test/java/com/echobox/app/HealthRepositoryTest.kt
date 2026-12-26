package com.echobox.app

import com.echobox.app.core.network.ApiException
import com.echobox.app.data.HealthRepository
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.io.File

/**
 * HealthRepository 单元测试：使用 OkHttp MockWebServer 在本地模拟 HTTP 响应，
 * 无需启动真实 Go 后端即可验证正常解析、HTTP 错误码及畸形 JSON 处理。
 */
class HealthRepositoryTest {
    private lateinit var server: MockWebServer

    @Before
    fun setUp() {
        server = MockWebServer()
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `fetchHealth parses shared contract fixture`() = runBlocking {
        val fixtureJson = findContractFile("contracts/fixtures/health_ok.json").readText()
        server.enqueue(
            MockResponse()
                .setResponseCode(200)
                .addHeader("Content-Type", "application/json")
                .setBody(fixtureJson),
        )

        val repository = HealthRepository(baseUrl = server.url("/").toString().trimEnd('/'))
        val result = repository.fetchHealth()

        assertTrue("expected success but got ${result.exceptionOrNull()}", result.isSuccess)
        val payload = result.getOrThrow()
        assertEquals("ok", payload.status)
        assertEquals("echobox-backend", payload.service)
        assertEquals("0.1.0-dev", payload.version)
        assertEquals("2026-12-02T00:00:00Z", payload.timestamp)

        val recorded = server.takeRequest()
        assertEquals("GET", recorded.method)
        assertEquals("/health", recorded.path)
    }

    @Test
    fun `fetchHealth returns failure on HTTP 500`() = runBlocking {
        server.enqueue(MockResponse().setResponseCode(500).setBody("internal error"))

        val repository = HealthRepository(baseUrl = server.url("/").toString().trimEnd('/'))
        val result = repository.fetchHealth()

        assertTrue("expected failure on HTTP 500", result.isFailure)
    }

    @Test
    fun `fetchHealth parses ErrorResponse envelope on HTTP error`() = runBlocking {
        val errorJson = findContractFile("contracts/fixtures/error_bad_request.json").readText()
        server.enqueue(
            MockResponse()
                .setResponseCode(503)
                .addHeader("Content-Type", "application/json")
                .setBody(errorJson),
        )

        val repository = HealthRepository(baseUrl = server.url("/").toString().trimEnd('/'))
        val result = repository.fetchHealth()

        assertTrue("expected failure on HTTP 503", result.isFailure)
        val ex = result.exceptionOrNull()
        assertTrue("expected ApiException but got $ex", ex is ApiException)
        val apiEx = ex as ApiException
        assertEquals(503, apiEx.httpStatus)
        assertEquals("INVALID_ARGUMENT", apiEx.error.code)
        assertEquals("content must not be empty", apiEx.error.message)
        assertEquals("req_01", apiEx.error.requestId)
    }

    @Test
    fun `fetchHealth returns failure on malformed JSON`() = runBlocking {
        server.enqueue(MockResponse().setResponseCode(200).setBody("{not-json"))

        val repository = HealthRepository(baseUrl = server.url("/").toString().trimEnd('/'))
        val result = repository.fetchHealth()

        assertTrue("expected failure on malformed JSON", result.isFailure)
    }

    private fun findContractFile(relativePath: String): File {
        var dir: File? = File(".").canonicalFile
        while (dir != null) {
            val candidate = File(dir, relativePath)
            if (candidate.exists()) {
                return candidate
            }
            dir = dir.parentFile
        }
        error("Could not locate $relativePath from ${File(".").canonicalPath}")
    }
}
