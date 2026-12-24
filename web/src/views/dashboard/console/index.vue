<!-- 工作台页面 -->
<template>
  <div>
    <CardList />

    <ElRow :gutter="20">
      <ElCol :md="10">
        <ActiveUser />
      </ElCol>
      <ElCol :md="14">
        <SalesOverview />
      </ElCol>
    </ElRow>

    <ElRow :gutter="20">
      <ElCol :lg="12">
        <NewUser />
      </ElCol>
      <ElCol :sm="12" :lg="6">
        <DynamicStats />
      </ElCol>
      <ElCol :sm="12" :lg="6">
        <TodoList />
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import CardList from './modules/card-list.vue'
  import ActiveUser from './modules/active-user.vue'
  import DynamicStats from './modules/dynamic-stats.vue'
  import SalesOverview from './modules/sales-overview.vue'
  import TodoList from './modules/todo-list.vue'
  import NewUser from './modules/new-user.vue'

  defineOptions({ name: 'Console' })
</script>
