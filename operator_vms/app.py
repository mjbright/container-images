#!/usr/bin/env python3

import hashlib
import json
import threading
import time
from kubernetes import client, config, watch
from kubernetes.client.rest import ApiException

API_GROUP = "virtualmachines.com"
API_VERSION = "v1"
#DEFAULT_IMAGE = "alpine:3.19"
DEFAULT_IMAGE = "mjbright/k8s-demo:debian1"

# Map CRD plural names to OS types
CRD_TYPES = {
    "linvms": "linux",
    "winvms": "windows",
}

OS_TO_PLURAL = {v: k for k, v in CRD_TYPES.items()}

def compute_spec_hash(spec: dict) -> str:
    """Returns a short deterministic hash of the CRD spec to detect edits."""
    raw = json.dumps(spec, sort_keys=True).encode("utf-8")
    return hashlib.sha256(raw).hexdigest()[:12]

def build_simulated_pod(cr_obj: dict, os_type: str) -> client.V1Pod:
    """Builds a lightweight single-container Linux Pod to simulate a VM."""
    meta = cr_obj["metadata"]
    spec = cr_obj.get("spec", {})
    vm_name = meta["name"]
    namespace = meta["namespace"]
    pod_name = f"sim-{os_type}-{vm_name}"

    # Fixed lightweight footprint for simulation
    #cpu = str(spec.get("cpu", "250m"))
    #memory = str(spec.get("memory", "256Mi"))
    cpu = "512m"
    memory = "1Gi"

    # Default to a tiny Linux base image for both Linux and Windows simulations
    requested_image = spec.get("image", DEFAULT_IMAGE)
    image = DEFAULT_IMAGE if "windows" in requested_image.lower() else requested_image

    # Simulate an OS boot sequence and keep the Pod alive
    sim_script = (
      f"echo '[BOOT] Starting simulated {os_type.upper()} VM: {vm_name} (requested={requested_image}, image={image})'; "
      f"echo '[INFO] Simulated Cores={spec.get('cores', 4)}, RAM={spec.get('memory', '1Gi')}, Disk={spec.get('disk', '4Gi')}, FS={spec.get('fs', 'ext4')}'; "
      "echo '[READY] Simulation active.'; "
      )

    if "mjbright/k8s-demo:" in image or "mjbright/docker-demo:" in image:
        sim_script += "/app/demo-binary -l 80 -L 0 -R 0"
    else:
        sim_script += "sleep infinity"

    # Link Pod lifecycle to the parent CRD for automatic garbage collection
    owner_ref = client.V1OwnerReference(
        api_version=f"{API_GROUP}/{API_VERSION}",
        kind=cr_obj["kind"],
        name=vm_name,
        uid=meta["uid"],
        controller=True,
        block_owner_deletion=True,
    )

    container = client.V1Container(
        name="vm-simulator",
        image=image,
        command=["/bin/sh", "-c", sim_script],
        env=[
            client.V1EnvVar(name="SIMULATED_OS", value=os_type),
            client.V1EnvVar(name="VM_NAME", value=vm_name),
            client.V1EnvVar(name="REQUESTED_IMAGE", value=requested_image),
        ],
        resources=client.V1ResourceRequirements(
            requests={"cpu": cpu, "memory": memory},
            limits={"cpu": cpu, "memory": memory},
        ),
    )

    return client.V1Pod(
        api_version="v1",
        kind="Pod",
        metadata=client.V1ObjectMeta(
            name=pod_name,
            namespace=namespace,
            labels={
                "app": "simulated-vm",
                "vm-name": vm_name,
                "os-type": os_type,
            },
            annotations={
                            "virtualmachines.com": compute_spec_hash(spec),
                        },
            owner_references=[owner_ref],
        ),
        spec=client.V1PodSpec(
            containers=[container],
            restart_policy="Never",
            automount_service_account_token=False,
            termination_grace_period_seconds=1,
        ),
    )


def reconcile_vm_pod(core_v1: client.CoreV1Api, cr_obj: dict, os_type: str):
    """Creates the simulated VM Pod, or recreates it if the VM spec changed."""
    desired_pod = build_simulated_pod(cr_obj, os_type)
    namespace = desired_pod.metadata.namespace
    pod_name = desired_pod.metadata.name
    desired_hash = desired_pod.metadata.annotations["virtualmachines.com"]
    image = desired_pod.spec.containers[0].image

    try:
        existing_pod = core_v1.read_namespaced_pod(name=pod_name, namespace=namespace)
        existing_hash = (existing_pod.metadata.annotations or {}).get("virtualmachines.com")

        # If spec was modified and Pod isn't already deleting, delete it so watch_pods/reconcile recreates it
        if existing_hash != desired_hash and not existing_pod.metadata.deletion_timestamp:
            print(f"[UPDATE] Spec changed for '{pod_name}'; recreating Pod...")
            core_v1.delete_namespaced_pod(name=pod_name, namespace=namespace)
    except ApiException as e:
        if e.status == 404:
            try:
                core_v1.create_namespaced_pod(namespace=namespace, body=desired_pod)
                image = desired_pod.spec.containers[0].image
                print(f"[CREATED] Simulated {os_type} VM Pod '{namespace}/{pod_name}' (image: {image})")
            except ApiException as create_err:
                if create_err.status != 409:
                    print(f"[ERROR] Failed to create Pod '{pod_name}': {create_err}")
        else:
            print(f"[ERROR] Failed reading Pod '{pod_name}': {e}")


def sync_vm_status(custom_api: client.CustomObjectsApi, pod: client.V1Pod):
    """Mirrors Pod phase, IP, node, and scheduling warnings onto the parent VM's .status."""
    labels = pod.metadata.labels or {}
    vm_name = labels.get("vm-name")
    os_type = labels.get("os-type")
    plural = OS_TO_PLURAL.get(os_type)
    if not (vm_name and plural):
        return

    phase = pod.status.phase or "Unknown"
    message = ""
    if phase == "Pending" and pod.status.conditions:
        for cond in pod.status.conditions:
            if cond.status == "False" and cond.message:
                message = f"{cond.reason}: {cond.message}"
                break

    status_patch = {
        "status": {
            "phase": phase,
            "podName": pod.metadata.name,
            "podIP": pod.status.pod_ip or "",
            "nodeName": pod.spec.node_name or "",
            "message": message,
        }
    }

    try:
        custom_api.patch_namespaced_custom_object_status(
            group=API_GROUP,
            version=API_VERSION,
            namespace=pod.metadata.namespace,
            plural=plural,
            name=vm_name,
            body=status_patch,
        )
    except ApiException as e:
        # 404 happens if CRD lacks 'subresources: status: {}' or VM was already deleted
        if e.status != 404:
            print(f"[WARN] Could not patch status for {plural}/{vm_name}: {e}")


def delete_parent_vm(custom_api: client.CustomObjectsApi, pod: client.V1Pod, reason: str):
    """Deletes the parent LinVM/WinVM object when its simulated Pod terminates."""
    labels = pod.metadata.labels or {}
    vm_name = labels.get("vm-name")
    os_type = labels.get("os-type")
    plural = OS_TO_PLURAL.get(os_type)
    if not (vm_name and plural):
        return

    try:
        custom_api.delete_namespaced_custom_object(
            group=API_GROUP,
            version=API_VERSION,
            namespace=pod.metadata.namespace,
            plural=plural,
            name=vm_name,
        )
        print(f"[AUTO-DELETE] Deleted {plural}/{vm_name} because Pod terminated ({reason})")
    except ApiException as e:
        if e.status != 404:
            print(f"[ERROR] Failed to delete {plural}/{vm_name}: {e}")


def watch_crd(plural: str, os_type: str):
    """Watches LinVM or WinVM objects across all namespaces."""
    custom_api = client.CustomObjectsApi()
    core_v1 = client.CoreV1Api()
    watcher = watch.Watch()

    print(f"[WATCHING] {API_GROUP}/{API_VERSION}/{plural}...")
    while True:
        try:
            for event in watcher.stream(
                custom_api.list_cluster_custom_object,
                group=API_GROUP,
                version=API_VERSION,
                plural=plural,
            ):
                event_type = event["type"]
                cr_obj = event["object"]

                # Skip events if the VM is already in the middle of being deleted
                if cr_obj.get("metadata", {}).get("deletionTimestamp"):
                    continue

                if event_type in ("ADDED", "MODIFIED"):
                    reconcile_vm_pod(core_v1, cr_obj, os_type)
                elif event_type == "DELETED":
                    vm_name = cr_obj["metadata"]["name"]
                    print(f"[DELETED] CRD '{vm_name}' removed; Kubernetes GC will clean up Pod.")
        except Exception as e:
            #print(f"[WARN] Watch stream for {plural} interrupted ({e}), reconnecting... [does object type exist?]")
            print(f"[WARN] Watch stream for {plural} interrupted, reconnecting... [does object type exist?]")
            time.sleep(3)


def watch_simulated_pods():
    """Watches simulated VM Pods to sync status and delete parent CRs if a Pod terminates."""
    custom_api = client.CustomObjectsApi()
    core_v1 = client.CoreV1Api()
    watcher = watch.Watch()

    print("[WATCHING] Simulated VM Pods (app=simulated-vm)...")
    while True:
        try:
            for event in watcher.stream(
                core_v1.list_pod_for_all_namespaces,
                label_selector="app=simulated-vm",
            ):
                event_type = event["type"]
                pod = event["object"]
                phase = pod.status.phase

                if event_type == "DELETED":
                    delete_parent_vm(custom_api, pod, reason="Pod deleted")
                elif phase in ("Succeeded", "Failed"):
                    delete_parent_vm(custom_api, pod, reason=f"Pod phase={phase}")
                else:
                    sync_vm_status(custom_api, pod)
        except Exception as e:
            print(f"[WARN] Pod watch stream interrupted ({e}), reconnecting...")
            time.sleep(3)


def main():
    # Load local kubeconfig (use config.load_incluster_config() when running inside a Pod)
    try:
        config.load_incluster_config()
    except config.ConfigException:
        config.load_kube_config()

    for plural, os_type in CRD_TYPES.items():
        threading.Thread(target=watch_crd, args=(plural, os_type), daemon=True).start()

    threading.Thread(target=watch_simulated_pods, daemon=True).start()

    # Keep main thread alive
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\nShutting down controller...")


if __name__ == "__main__":
    main()
