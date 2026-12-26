package com.echobox.app.feature.notes.data

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import com.echobox.app.BuildConfig
import com.echobox.app.core.database.EchoBoxDatabase

/**
 * 基于 WorkManager 的后台 Outbox 同步任务：仅在网络连接可用时触发幂等推送与增量拉取。
 */
class NotesSyncWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {
    override suspend fun doWork(): Result {
        val db = EchoBoxDatabase.getInstance(applicationContext)
        val repository = OfflineFirstNotesRepository(
            noteDao = db.noteDao(),
            outboxDao = db.outboxDao(),
            remote = HttpNotesRemoteDataSource(baseUrl = BuildConfig.API_BASE_URL),
        )
        val summary = repository.syncPendingAndPull().getOrElse {
            return Result.retry()
        }
        return if (summary.failedCount > 0) Result.retry() else Result.success()
    }

    companion object {
        const val UNIQUE_WORK_NAME = "echobox_notes_sync"

        fun enqueue(context: Context) {
            val constraints = Constraints.Builder()
                .setRequiredNetworkType(NetworkType.CONNECTED)
                .build()
            val request = OneTimeWorkRequestBuilder<NotesSyncWorker>()
                .setConstraints(constraints)
                .build()
            WorkManager.getInstance(context.applicationContext)
                .enqueueUniqueWork(UNIQUE_WORK_NAME, ExistingWorkPolicy.KEEP, request)
        }
    }
}
