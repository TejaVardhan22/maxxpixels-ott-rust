package com.maxxpixels.ui.components

import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.LocalFireDepartment
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil.compose.AsyncImage
import com.maxxpixels.ui.theme.MaxxColors

/** Shared OTT navigation used by Home and drill-down screens. */
@Composable
fun MaxxBottomNav(
    selectedTab: Int,
    avatarUrl: String,
    onSelectTab: (Int) -> Unit,
    modifier: Modifier = Modifier
) {
    val tabs = listOf(
        Triple("Home", Icons.Rounded.Home, 0),
        Triple("Search", Icons.Rounded.Search, 1),
        Triple("New", Icons.Rounded.LocalFireDepartment, 2),
        Triple("Profile", Icons.Rounded.Person, 3)
    )
    Box(
        modifier = modifier
            .fillMaxWidth()
            .navigationBarsPadding()
            .padding(horizontal = 20.dp, vertical = 12.dp)
    ) {
        // Outer frosted capsule container
        Surface(
            color = MaxxColors.SurfaceDark.copy(alpha = 0.92f),
            shape = RoundedCornerShape(30.dp),
            border = BorderStroke(1.dp, Color.White.copy(alpha = 0.10f)),
            shadowElevation = 16.dp,
            modifier = Modifier
                .fillMaxWidth()
                .height(70.dp)
        ) {
            BoxWithConstraints(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(horizontal = 8.dp, vertical = 8.dp)
            ) {
                val tabWidthDp: Dp = maxWidth / tabs.size
                val pillWidthDp: Dp = tabWidthDp - 8.dp

                // Active pill position (slides between tabs, centered in slot)
                val pillX by animateDpAsState(
                    targetValue = (tabWidthDp * selectedTab.toFloat()) + ((tabWidthDp - pillWidthDp) / 2f),
                    animationSpec = spring(
                        dampingRatio = 0.8f,
                        stiffness = 400f
                    ),
                    label = "navPillSlide"
                )

                // Sliding active pill (icon only, theme color)
                Box(
                    modifier = Modifier
                        .offset(x = pillX)
                        .width(pillWidthDp)
                        .height(54.dp)
                        .clip(RoundedCornerShape(20.dp))
                        .background(MaxxColors.Primary),
                    contentAlignment = Alignment.Center
                ) {
                    tabs.forEachIndexed { index, (label, icon, _) ->
                        if (index == selectedTab) {
                            val showAvatar = index == 3 && avatarUrl.isNotBlank()
                            if (showAvatar) {
                                AsyncImage(
                                    model = avatarUrl,
                                    contentDescription = label,
                                    contentScale = ContentScale.Crop,
                                    modifier = Modifier
                                        .size(30.dp)
                                        .clip(CircleShape)
                                )
                            } else {
                                Icon(
                                    imageVector = icon,
                                    contentDescription = label,
                                    tint = MaxxColors.CinemaBlack,
                                    modifier = Modifier.size(28.dp)
                                )
                            }
                        }
                    }
                }

                // Inactive tab icons (fixed slots, dimmed)
                Row(
                    modifier = Modifier.fillMaxSize(),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    tabs.forEachIndexed { index, (label, icon, _) ->
                        val active = selectedTab == index
                        Column(
                            modifier = Modifier
                                .weight(1f)
                                .fillMaxHeight()
                                .clickable { onSelectTab(index) },
                            horizontalAlignment = Alignment.CenterHorizontally,
                            verticalArrangement = Arrangement.Center
                        ) {
                            if (!active) {
                                val showAvatar = index == 3 && avatarUrl.isNotBlank()
                                if (showAvatar) {
                                    AsyncImage(
                                        model = avatarUrl,
                                        contentDescription = label,
                                        contentScale = ContentScale.Crop,
                                        modifier = Modifier
                                            .size(28.dp)
                                            .clip(CircleShape)
                                    )
                                } else {
                                    Icon(
                                        imageVector = icon,
                                        contentDescription = label,
                                        tint = Color.White.copy(alpha = 0.45f),
                                        modifier = Modifier.size(26.dp)
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
