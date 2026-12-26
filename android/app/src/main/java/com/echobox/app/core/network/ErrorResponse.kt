package com.echobox.app.core.network

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import java.io.IOException

/**
 * 对应后端统一错误信封（与 contracts/openapi.yaml 中 ErrorResponse 保持一致）。
 */
@Serializable
data class ErrorResponse(
    val code: String,
    val message: String,
    @SerialName("request_id") val requestId: String,
)

/**
 * 当服务端返回符合 ErrorResponse 契约的非 2xx 响应时抛出的结构化异常。
 */
class ApiException(
    val httpStatus: Int,
    val error: ErrorResponse,
) : IOException("HTTP $httpStatus [${error.code}] ${error.message} (request_id=${error.requestId})")

/**
 * 严格解析后端 ErrorResponse 信封；响应体不符合契约时返回 null 以便调用方回退到通用 IOException。
 */
object ErrorEnvelopeParser {
    private val strictJson = Json { ignoreUnknownKeys = false }

    fun parseOrNull(rawBody: String?): ErrorResponse? {
        if (rawBody.isNullOrBlank()) return null
        return try {
            val parsed = strictJson.decodeFromString<ErrorResponse>(rawBody)
            if (parsed.code.isBlank() || parsed.message.isBlank() || parsed.requestId.isBlank()) {
                null
            } else {
                parsed
            }
        } catch (_: SerializationException) {
            null
        } catch (_: IllegalArgumentException) {
            null
        }
    }
}
