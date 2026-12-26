package com.echobox.app.data

import com.echobox.app.core.network.ApiException
import com.echobox.app.core.network.ErrorEnvelopeParser
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException

/**
 * 对应后端 `GET /health` 返回的 JSON 数据模型（与 contracts/openapi.yaml 保持一致）。
 */
@Serializable
data class HealthResponse(
    val status: String,
    val service: String,
    val version: String,
    val timestamp: String,
)

/**
 * 健康检查数据源接口，便于在 ViewModel 单元测试中替换为内存 Fake 实现。
 */
interface HealthDataSource {
    suspend fun fetchHealth(): Result<HealthResponse>
}

/**
 * 基于 OkHttp 的真实网络仓库实现：负责请求 `/health` 并反序列化响应 JSON。
 */
class HealthRepository(
    private val baseUrl: String,
    private val client: OkHttpClient = OkHttpClient(),
    private val ioDispatcher: CoroutineDispatcher = Dispatchers.IO,
    // ignoreUnknownKeys = false 确保后端若返回契约之外的多余字段能及时暴露
    private val json: Json = Json { ignoreUnknownKeys = false },
) : HealthDataSource {
    override suspend fun fetchHealth(): Result<HealthResponse> = withContext(ioDispatcher) {
        val url = "${baseUrl.trimEnd('/')}/health"
        val request = Request.Builder()
            .url(url)
            .get()
            .build()

        try {
            // use {} 会在代码块结束时自动关闭 Response，防止底层连接泄漏
            client.newCall(request).execute().use { response ->
                if (!response.isSuccessful) {
                    val errorBody = response.body?.string()
                    val parsedError = ErrorEnvelopeParser.parseOrNull(errorBody)
                    if (parsedError != null) {
                        return@withContext Result.failure(ApiException(response.code, parsedError))
                    }
                    return@withContext Result.failure(
                        IOException("HTTP ${response.code} ${response.message}".trim()),
                    )
                }
                val body = response.body?.string()
                    ?: return@withContext Result.failure(IOException("Empty response body"))
                val parsed = json.decodeFromString<HealthResponse>(body)
                Result.success(parsed)
            }
        } catch (e: CancellationException) {
            // 协程取消异常必须原样向上抛出，不能吞掉，否则会破坏结构化并发的取消机制
            throw e
        } catch (e: Exception) {
            Result.failure(e)
        }
    }
}
