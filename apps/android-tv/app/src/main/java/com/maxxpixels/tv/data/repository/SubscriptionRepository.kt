package com.maxxpixels.tv.data.repository

import com.maxxpixels.tv.core.common.AppResult
import com.maxxpixels.tv.data.remote.*
import com.maxxpixels.tv.data.remote.api.MaxxApi
import com.maxxpixels.tv.domain.model.SubscriptionPlan
import com.maxxpixels.tv.domain.model.SubscriptionStatus
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class SubscriptionRepository @Inject constructor(private val api: MaxxApi) {
    suspend fun getPlans(): AppResult<List<SubscriptionPlan>> = runCatching {
        val res = api.plans()
        if (!res.isSuccessful) return AppResult.Error("Failed to load plans", res.code())
        val plans = unwrapArray(res.body()).mapNotNull { o ->
            val id = o.pick("id", "planId", "plan_id")?.long() ?: return@mapNotNull null
            SubscriptionPlan(
                id = id,
                name = o.pick("name", "planName", "plan_name")?.str() ?: "Plan",
                price = o.pick("price", "amount")?.double() ?: 0.0,
                currency = o.pick("currency")?.str() ?: "INR",
                durationDays = o.pick("durationDays", "duration_days", "validityDays")?.int(),
                description = o.pick("description")?.str(),
            )
        }
        AppResult.Success(plans)
    }.getOrElse { AppResult.Error(it.message ?: "Plans error", cause = it) }

    suspend fun getMySubscription(): AppResult<SubscriptionStatus> = runCatching {
        val res = api.mySubscription()
        if (!res.isSuccessful) return AppResult.Error("Failed to load subscription", res.code())
        val o = unwrapObject(res.body()) ?: res.body().asObj()
        val status = o?.pick("status")?.str()?.uppercase() ?: o?.get("subscription").asObj()?.pick("status")?.str()?.uppercase()
        val isSub = o?.pick("isSubscribed","is_subscribed")?.bool() ?: (o?.pick("isBuy","is_buy")?.int() == 1) ?: (status in setOf("ACTIVE","TRIALING","AUTHENTICATED"))
        AppResult.Success(
            SubscriptionStatus(
                isSubscribed = isSub,
                planName = o?.pick("package_name","packageName","planName","plan_name")?.str() ?: o?.get("subscription").asObj()?.pick("planName","plan_name")?.str(),
                expiryDate = o?.pick("expire_date","expiryDate","end_date","endDate")?.str() ?: o?.get("subscription").asObj()?.pick("endDate","end_date")?.str(),
                planId = o?.pick("package_id","planId","plan_id")?.long(),
            )
        )
    }.getOrElse { AppResult.Error(it.message ?: "Subscription error", cause = it) }
}
