package com.echobox.app.core.designsystem

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf

/**
 * 通过 CompositionLocal 在 Compose 树中向下传递 EchoBox 自定义语义色板，
 * 让任意子组件都能直接读取 `EchoBoxTheme.colors`，而不必手动层层传参。
 */
val LocalEchoBoxColors = staticCompositionLocalOf { EchoBoxSemanticColors.light() }

/**
 * EchoBox 全局主题容器：根据系统深色/浅色模式切换语义色板，并同步映射到 Material 3 主题。
 */
@Composable
fun EchoBoxTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit,
) {
    val semanticColors = if (darkTheme) {
        EchoBoxSemanticColors.dark()
    } else {
        EchoBoxSemanticColors.light()
    }

    // 将 EchoBox 语义颜色映射为 Material 3 标准 ColorScheme，供 Button/Card 等组件默认使用
    val colorScheme = if (darkTheme) {
        darkColorScheme(
            primary = semanticColors.accent,
            onPrimary = semanticColors.onAccent,
            background = semanticColors.background,
            onBackground = semanticColors.labelPrimary,
            surface = semanticColors.surface,
            onSurface = semanticColors.labelPrimary,
            surfaceVariant = semanticColors.surfaceElevated,
            onSurfaceVariant = semanticColors.labelSecondary,
            outline = semanticColors.separator,
            outlineVariant = semanticColors.separator,
            error = semanticColors.error,
            errorContainer = semanticColors.errorContainer,
            onErrorContainer = semanticColors.onErrorContainer,
        )
    } else {
        lightColorScheme(
            primary = semanticColors.accent,
            onPrimary = semanticColors.onAccent,
            background = semanticColors.background,
            onBackground = semanticColors.labelPrimary,
            surface = semanticColors.surface,
            onSurface = semanticColors.labelPrimary,
            surfaceVariant = semanticColors.surfaceElevated,
            onSurfaceVariant = semanticColors.labelSecondary,
            outline = semanticColors.separator,
            outlineVariant = semanticColors.separator,
            error = semanticColors.error,
            errorContainer = semanticColors.errorContainer,
            onErrorContainer = semanticColors.onErrorContainer,
        )
    }

    // 注入 LocalEchoBoxColors 后再包裹 MaterialTheme，保证自定义颜色与 Material 组件风格统一
    CompositionLocalProvider(LocalEchoBoxColors provides semanticColors) {
        MaterialTheme(
            colorScheme = colorScheme,
            typography = EchoBoxTypography,
            shapes = EchoBoxShapes,
            content = content,
        )
    }
}

/**
 * 便捷访问入口，用于在 Composable 中通过 `EchoBoxTheme.colors` 获取当前主题的语义颜色。
 */
object EchoBoxTheme {
    val colors: EchoBoxSemanticColors
        @Composable
        get() = LocalEchoBoxColors.current
}
