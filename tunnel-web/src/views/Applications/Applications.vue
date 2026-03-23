<template>
    <div style="text-align: left">
      <el-button type="primary" @click="dialogFormVisible = true">
        New Application
      </el-button>
    </div>
    <el-table :data="appList" style="width: 100%">
      <el-table-column type="index" label="ID" width="80" />
      <el-table-column prop="name" label="Name" width="120" />
      <el-table-column prop="type" label="Type" width="80" />
      <el-table-column prop="local_port" label="Local Port" width="120" />
      <el-table-column prop="local_ip" label="Local IP" width="180" />
      <el-table-column prop="entry_domain" label="Entry" width="280" />
      <el-table-column prop="entry_port" label="Entry Port" width="120" />
      <el-table-column prop="proxy" label="Proxy" width="200" />
      <el-table-column prop="proxy_port" label="Proxy Port" width="120" />
  
      <el-table-column fixed="right" label="Operations">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="editHandleClick(row)"
            >Edit</el-button
          >
        </template>
      </el-table-column>
    </el-table>
  
    <!-- Form -->
    <el-dialog style="width: 35%" v-model="dialogFormVisible" title="New Application">
      <el-form :model="form" label-width="10rem">
        <input type="hidden" v-model="form.id" />
        <el-form-item label="Application Name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="Application Type">
          <el-select v-model="form.type" placeholder="please select your type">
            <el-option label="Http" value="http" />
            <el-option label="Https" value="https" />
            <el-option label="SSH" value="ssh" />
          </el-select>
        </el-form-item>
        <el-form-item label="Local IP">
          <el-input v-model="form.local_ip" />
        </el-form-item>
        <el-form-item label="Local Port">
          <el-input v-model="form.local_port" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button type="primary" @click="onSubmit">Confirm</el-button>
          <el-button @click="dialogFormVisible = false">Cancel</el-button>
        </span>
      </template>
    </el-dialog>
</template>
<script lang="ts" setup>
import { reactive, ref, onBeforeMount } from "vue";
import { app, getApplications, addApplication, editApplication } from "./Applications.ts";

let appList = reactive([] as app[]);

const dialogFormVisible = ref(false);

const form = reactive({
  id: 0,
  name: "",
  type: "",
  local_port: 0,
  local_ip: "127.0.0.1",
});


const onSubmit = () => {
  if (form.id > 0) {
    edit();
  } else {
    add();
  }
};

function loadList() {
  getApplications()
    .then(function (res) {
      //清空数组,并重新赋值
      appList.splice(0);
      for (let a of res.data) {
        let item = {
          id: a.id,
          name: a.name,
          type: a.type,
          local_port: a.local_port,
          local_ip: a.local_ip,
          entry_domain: a.entry_domain,
          entry_port: a.entry_port,
          proxy: a.proxy,
          proxy_port: a.proxy_port,
        };
        appList.push(item);
      }
    })
    .catch((res) => {
      console.log(res);
    });
}

function add() {
  addApplication(form as app)
    .then((res) => {
      console.log(res)
      //重新加载列表
      loadList();
      //关闭弹窗
      dialogFormVisible.value = false;
    })
    .catch((res) => {
      console.log(res);
    });
}

function edit() {
  editApplication(form as app)
    .then(() => {
      //重新加载列表
      loadList();
      //关闭弹窗
      dialogFormVisible.value = false;
    })
    .catch((res) => {
      console.log(res);
    });
}

onBeforeMount(() => {
    loadList()
})

const editHandleClick = (row: app) => {
  form.id = row.id;
  form.name = row.name;
  form.type = row.type;
  form.local_ip = row.local_ip;
  form.local_port = row.local_port;
  dialogFormVisible.value = true;
};
</script>

<style scoped>
.el-button--text {
  margin-right: 15px;
}

.el-select {
  width: 300px;
}

.el-input {
  width: 300px;
}

.dialog-footer button:first-child {
  margin-right: 10px;
}
</style>