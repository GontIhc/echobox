package com.echobox.app.feature.notes.data

import com.echobox.app.core.network.ApiException
import com.echobox.app.core.network.ErrorEnvelopeParser
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.IOException

interface NotesRemoteDataSource {
    suspend fun createNote(content: String, clientId: String?): Result<NoteDto>

    suspend fun listNotes(updatedAfter: String?): Result<List<NoteDto>>

    suspend fun updateNote(id: String, request: UpdateNoteRequestDto): Result<NoteDto>

    suspend fun searchNotes(
        query: String,
        status: String? = null,
        tag: String? = null,
    ): Result<List<NoteDto>>
}

@OptIn(ExperimentalSerializationApi::class)
class HttpNotesRemoteDataSource(
    private val baseUrl: String,
    private val client: OkHttpClient = OkHttpClient(),
    private val ioDispatcher: CoroutineDispatcher = Dispatchers.IO,
    private val json: Json = Json {
        ignoreUnknownKeys = false
        explicitNulls = false
    },
) : NotesRemoteDataSource {
    override suspend fun createNote(content: String, clientId: String?): Result<NoteDto> =
        withContext(ioDispatcher) {
            val payload = CreateNoteRequestDto(content = content, clientId = clientId)
            val bodyJson = json.encodeToString(CreateNoteRequestDto.serializer(), payload)
            val request = Request.Builder()
                .url("${baseUrl.trimEnd('/')}/notes")
                .post(bodyJson.toRequestBody(JSON_MEDIA_TYPE))
                .build()

            executeJsonRequest(request) { body ->
                json.decodeFromString(NoteDto.serializer(), body)
            }
        }

    override suspend fun listNotes(updatedAfter: String?): Result<List<NoteDto>> =
        withContext(ioDispatcher) {
            val urlBuilder = "${baseUrl.trimEnd('/')}/notes".toHttpUrl().newBuilder()
            if (!updatedAfter.isNullOrBlank()) {
                urlBuilder.addQueryParameter("updated_after", updatedAfter)
            }
            val request = Request.Builder()
                .url(urlBuilder.build())
                .get()
                .build()

            executeJsonRequest(request) { body ->
                json.decodeFromString(NotesListResponseDto.serializer(), body).items
            }
        }

    override suspend fun updateNote(id: String, request: UpdateNoteRequestDto): Result<NoteDto> =
        withContext(ioDispatcher) {
            val bodyJson = json.encodeToString(UpdateNoteRequestDto.serializer(), request)
            val httpUrl = "${baseUrl.trimEnd('/')}/notes".toHttpUrl().newBuilder()
                .addPathSegment(id)
                .build()
            val httpRequest = Request.Builder()
                .url(httpUrl)
                .patch(bodyJson.toRequestBody(JSON_MEDIA_TYPE))
                .build()

            executeJsonRequest(httpRequest) { body ->
                json.decodeFromString(NoteDto.serializer(), body)
            }
        }

    override suspend fun searchNotes(
        query: String,
        status: String?,
        tag: String?,
    ): Result<List<NoteDto>> = withContext(ioDispatcher) {
        val urlBuilder = "${baseUrl.trimEnd('/')}/notes/search".toHttpUrl().newBuilder()
            .addQueryParameter("q", query)
        if (!status.isNullOrBlank()) {
            urlBuilder.addQueryParameter("status", status)
        }
        if (!tag.isNullOrBlank()) {
            urlBuilder.addQueryParameter("tag", tag)
        }
        val request = Request.Builder()
            .url(urlBuilder.build())
            .get()
            .build()

        executeJsonRequest(request) { body ->
            json.decodeFromString(NotesListResponseDto.serializer(), body).items
        }
    }

    private fun <T> executeJsonRequest(
        request: Request,
        decode: (String) -> T,
    ): Result<T> = try {
        client.newCall(request).execute().use { response ->
            val rawBody = response.body?.string()
            if (!response.isSuccessful) {
                val parsedError = ErrorEnvelopeParser.parseOrNull(rawBody)
                if (parsedError != null) {
                    return Result.failure(ApiException(response.code, parsedError))
                }
                return Result.failure(
                    IOException("HTTP ${response.code} ${response.message}".trim()),
                )
            }
            if (rawBody.isNullOrBlank()) {
                return Result.failure(IOException("Empty response body"))
            }
            Result.success(decode(rawBody))
        }
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        Result.failure(e)
    }

    companion object {
        private val JSON_MEDIA_TYPE = "application/json; charset=utf-8".toMediaType()
    }
}
