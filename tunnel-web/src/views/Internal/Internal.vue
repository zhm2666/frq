<template>
    <div class="common-layout">
        <el-container>
            <el-aside width="200px">
                <SidebarMenu></SidebarMenu>
            </el-aside>
            <el-main>
                <RouterView></RouterView>
            </el-main>
        </el-container>
    </div>
</template>
<script lang="ts" setup>
import SidebarMenu from "../../components/SidebarMenu.vue";
import { onBeforeMount } from "vue";
import { useRouter } from "vue-router";
let router = useRouter();
onBeforeMount(() => {
    router.push("/apps");
});
</script>