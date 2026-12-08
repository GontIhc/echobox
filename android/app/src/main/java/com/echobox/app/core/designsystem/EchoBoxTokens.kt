package com.echobox.app.core.designsystem

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * Raw token specification mirrored from contracts/client/design-tokens.json.
 * Kept in pure Kotlin types so GuardStandardsTest can verify exact parity on JVM.
 * 原始设计 Token 镜像表：使用纯 Kotlin Map 存储，方便 JVM 单元测试直接与跨端 JSON 逐键比对。
 */
object EchoBoxTokenSpec {
    val lightColors: Map<String, String> = mapOf(
        "background" to "#F2F2F7",
        "surface" to "#FFFFFF",
        "surfaceElevated" to "#F9F9FB",
        "labelPrimary" to "#1C1C1E",
        "labelSecondary" to "#636366",
        "separator" to "#C6C6C8",
        "accent" to "#007AFF",
        "onAccent" to "#FFFFFF",
        "success" to "#34C759",
        "successContainer" to "#E8F8ED",
        "onSuccessContainer" to "#1B6E30",
        "warning" to "#FF9500",
        "warningContainer" to "#FFF4E5",
        "onWarningContainer" to "#8A4F00",
        "error" to "#FF3B30",
        "errorContainer" to "#FFEBEA",
        "onErrorContainer" to "#A81C14",
    )

    val darkColors: Map<String, String> = mapOf(
        "background" to "#000000",
        "surface" to "#1C1C1E",
        "surfaceElevated" to "#2C2C2E",
        "labelPrimary" to "#FFFFFF",
        "labelSecondary" to "#AEAEB2",
        "separator" to "#38383A",
        "accent" to "#0A84FF",
        "onAccent" to "#FFFFFF",
        "success" to "#30D158",
        "successContainer" to "#12351C",
        "onSuccessContainer" to "#7EE79A",
        "warning" to "#FF9F0A",
        "warningContainer" to "#3A2608",
        "onWarningContainer" to "#FFC56E",
        "error" to "#FF453A",
        "errorContainer" to "#3B1513",
        "onErrorContainer" to "#FF9A94",
    )

    val spacingDp: Map<String, Int> = mapOf(
        "xs" to 4,
        "sm" to 8,
        "md" to 12,
        "lg" to 16,
        "xl" to 20,
        "xxl" to 24,
    )

    val radiusDp: Map<String, Int> = mapOf(
        "sm" to 8,
        "md" to 12,
        "lg" to 16,
        "xl" to 20,
    )

    val typographySp: Map<String, Pair<Int, Int>> = mapOf(
        "largeTitle" to (34 to 41),
        "title1" to (28 to 34),
        "title2" to (22 to 28),
        "headline" to (17 to 22),
        "body" to (17 to 22),
        "subheadline" to (15 to 20),
        "footnote" to (13 to 18),
        "caption" to (12 to 16),
    )
}

fun parseHexColor(hex: String): Color {
    require(hex.length == 7 && hex.startsWith("#")) {
        "Expected #RRGGBB hex color, got '$hex'"
    }
    return Color(0xFF000000L or hex.removePrefix("#").toLong(16))
}

object EchoBoxSpacing {
    val xs: Dp = EchoBoxTokenSpec.spacingDp.getValue("xs").dp
    val sm: Dp = EchoBoxTokenSpec.spacingDp.getValue("sm").dp
    val md: Dp = EchoBoxTokenSpec.spacingDp.getValue("md").dp
    val lg: Dp = EchoBoxTokenSpec.spacingDp.getValue("lg").dp
    val xl: Dp = EchoBoxTokenSpec.spacingDp.getValue("xl").dp
    val xxl: Dp = EchoBoxTokenSpec.spacingDp.getValue("xxl").dp
}

object EchoBoxRadius {
    val sm: Dp = EchoBoxTokenSpec.radiusDp.getValue("sm").dp
    val md: Dp = EchoBoxTokenSpec.radiusDp.getValue("md").dp
    val lg: Dp = EchoBoxTokenSpec.radiusDp.getValue("lg").dp
    val xl: Dp = EchoBoxTokenSpec.radiusDp.getValue("xl").dp
}

data class EchoBoxSemanticColors(
    val background: Color,
    val surface: Color,
    val surfaceElevated: Color,
    val labelPrimary: Color,
    val labelSecondary: Color,
    val separator: Color,
    val accent: Color,
    val onAccent: Color,
    val success: Color,
    val successContainer: Color,
    val onSuccessContainer: Color,
    val warning: Color,
    val warningContainer: Color,
    val onWarningContainer: Color,
    val error: Color,
    val errorContainer: Color,
    val onErrorContainer: Color,
) {
    companion object {
        fun light(): EchoBoxSemanticColors = fromSpec(EchoBoxTokenSpec.lightColors)

        fun dark(): EchoBoxSemanticColors = fromSpec(EchoBoxTokenSpec.darkColors)

        private fun fromSpec(spec: Map<String, String>): EchoBoxSemanticColors = EchoBoxSemanticColors(
            background = parseHexColor(spec.getValue("background")),
            surface = parseHexColor(spec.getValue("surface")),
            surfaceElevated = parseHexColor(spec.getValue("surfaceElevated")),
            labelPrimary = parseHexColor(spec.getValue("labelPrimary")),
            labelSecondary = parseHexColor(spec.getValue("labelSecondary")),
            separator = parseHexColor(spec.getValue("separator")),
            accent = parseHexColor(spec.getValue("accent")),
            onAccent = parseHexColor(spec.getValue("onAccent")),
            success = parseHexColor(spec.getValue("success")),
            successContainer = parseHexColor(spec.getValue("successContainer")),
            onSuccessContainer = parseHexColor(spec.getValue("onSuccessContainer")),
            warning = parseHexColor(spec.getValue("warning")),
            warningContainer = parseHexColor(spec.getValue("warningContainer")),
            onWarningContainer = parseHexColor(spec.getValue("onWarningContainer")),
            error = parseHexColor(spec.getValue("error")),
            errorContainer = parseHexColor(spec.getValue("errorContainer")),
            onErrorContainer = parseHexColor(spec.getValue("onErrorContainer")),
        )
    }
}

private fun tokenTextStyle(key: String, weight: FontWeight): TextStyle {
    val (fontSize, lineHeight) = EchoBoxTokenSpec.typographySp.getValue(key)
    return TextStyle(
        fontSize = fontSize.sp,
        lineHeight = lineHeight.sp,
        fontWeight = weight,
    )
}

val EchoBoxTypography: Typography = Typography(
    displayLarge = tokenTextStyle("largeTitle", FontWeight.Bold),
    headlineLarge = tokenTextStyle("title1", FontWeight.Bold),
    headlineMedium = tokenTextStyle("title2", FontWeight.Bold),
    titleMedium = tokenTextStyle("headline", FontWeight.SemiBold),
    bodyLarge = tokenTextStyle("body", FontWeight.Normal),
    bodyMedium = tokenTextStyle("subheadline", FontWeight.Normal),
    bodySmall = tokenTextStyle("footnote", FontWeight.Normal),
    labelLarge = tokenTextStyle("subheadline", FontWeight.Medium),
    labelMedium = tokenTextStyle("footnote", FontWeight.Medium),
    labelSmall = tokenTextStyle("caption", FontWeight.Medium),
)

val EchoBoxShapes: Shapes = Shapes(
    small = RoundedCornerShape(EchoBoxRadius.sm),
    medium = RoundedCornerShape(EchoBoxRadius.md),
    large = RoundedCornerShape(EchoBoxRadius.lg),
    extraLarge = RoundedCornerShape(EchoBoxRadius.xl),
)
