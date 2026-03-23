<template>
  <div class="common-layout" style="margin: 0;">
    <el-container>
      <el-header class="header">
        <el-avatar style="margin-right: 2rem;"
          :size="50" 
          :src="user.avatar_url">
          <img src="https://mediahubdev.0voice.com/avatar/MIVKRCSg.jpg" />
        </el-avatar>
      </el-header>
      <el-main style="margin: 0; padding: 0">
        <RouterView></RouterView>
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import {reactive, onBeforeMount} from "vue";
import {getCookieValue} from "./utils/utils.ts";
import { useRouter } from 'vue-router';
const router = useRouter();
let user = reactive({
  name:"",
  avatar_url:"",
  id:0,
})
onBeforeMount(() => {
  let access_token = getCookieValue("sso_0voice_access_token");
  if (!access_token) {
    window.location.href = import.meta.env.VITE_USER_CENTER;
  }else{
    let userInfoStr = atob(access_token.split(".")[1]);
    user = JSON.parse(userInfoStr);
    router.push("/")
  }
});
</script>

<style scoped>
.header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  background-color: dimgray;
}

.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
  transition: filter 300ms;
}

.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}

.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>
