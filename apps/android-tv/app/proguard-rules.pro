-keep class com.maxxpixels.tv.data.remote.dto.** { *; }
-keepclassmembers class * {
    @kotlinx.serialization.SerialName <fields>;
}
-dontwarn org.slf4j.impl.StaticLoggerBinder
