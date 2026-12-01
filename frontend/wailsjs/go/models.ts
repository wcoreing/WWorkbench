export namespace app {
	
	export class PluginProtocolDO {
	    hostCapVersion: string;
	    path: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new PluginProtocolDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostCapVersion = source["hostCapVersion"];
	        this.path = source["path"];
	        this.content = source["content"];
	    }
	}
	export class ApiResult_WWorkbench_internal_app_PluginProtocolDO_ {
	    ok: boolean;
	    data: PluginProtocolDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_app_PluginProtocolDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], PluginProtocolDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_browser_Status_ {
	    ok: boolean;
	    data: browser.Status;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_browser_Status_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], browser.Status);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_homeclient_MarketListing_ {
	    ok: boolean;
	    data: homeclient.MarketListing;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_homeclient_MarketListing_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], homeclient.MarketListing);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_AgentChatResultDO_ {
	    ok: boolean;
	    data: model.AgentChatResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_AgentChatResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentChatResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_AgentSettingsDO_ {
	    ok: boolean;
	    data: model.AgentSettingsDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_AgentSettingsDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentSettingsDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_AgentSkillDO_ {
	    ok: boolean;
	    data: model.AgentSkillDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_AgentSkillDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentSkillDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_AgentThreadDetailDO_ {
	    ok: boolean;
	    data: model.AgentThreadDetailDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_AgentThreadDetailDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentThreadDetailDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_BackupPolicyDO_ {
	    ok: boolean;
	    data: model.BackupPolicyDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_BackupPolicyDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.BackupPolicyDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_BrowserExtPathDO_ {
	    ok: boolean;
	    data: model.BrowserExtPathDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_BrowserExtPathDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.BrowserExtPathDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_CloudAccountDO_ {
	    ok: boolean;
	    data: model.CloudAccountDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_CloudAccountDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.CloudAccountDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ComposeLogsDO_ {
	    ok: boolean;
	    data: model.ComposeLogsDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ComposeLogsDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ComposeLogsDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ConfigureProjectResourcesResultDO_ {
	    ok: boolean;
	    data: model.ConfigureProjectResourcesResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ConfigureProjectResourcesResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ConfigureProjectResourcesResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ConnectionDO_ {
	    ok: boolean;
	    data: model.ConnectionDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ConnectionDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ConnectionDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerDO_ {
	    ok: boolean;
	    data: model.ContainerDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerDatabaseLinkDO_ {
	    ok: boolean;
	    data: model.ContainerDatabaseLinkDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerDatabaseLinkDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerDatabaseLinkDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerEnvDO_ {
	    ok: boolean;
	    data: model.ContainerEnvDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerEnvDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerEnvDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerLogsDO_ {
	    ok: boolean;
	    data: model.ContainerLogsDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerLogsDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerLogsDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerRunPresetDO_ {
	    ok: boolean;
	    data: model.ContainerRunPresetDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerRunPresetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerRunPresetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContainerShellDO_ {
	    ok: boolean;
	    data: model.ContainerShellDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContainerShellDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerShellDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ContextBillDO_ {
	    ok: boolean;
	    data: model.ContextBillDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ContextBillDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContextBillDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_CursorCloudStatusDO_ {
	    ok: boolean;
	    data: model.CursorCloudStatusDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_CursorCloudStatusDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.CursorCloudStatusDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_CursorStageRuleDO_ {
	    ok: boolean;
	    data: model.CursorStageRuleDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_CursorStageRuleDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.CursorStageRuleDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_DDLResultDO_ {
	    ok: boolean;
	    data: model.DDLResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_DDLResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.DDLResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_DockerContextDO_ {
	    ok: boolean;
	    data: model.DockerContextDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_DockerContextDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.DockerContextDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ECSMonitorDO_ {
	    ok: boolean;
	    data: model.ECSMonitorDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ECSMonitorDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ECSMonitorDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_EnsureCursorStageRulesResultDO_ {
	    ok: boolean;
	    data: model.EnsureCursorStageRulesResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_EnsureCursorStageRulesResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.EnsureCursorStageRulesResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_EnsureHostBackupResultDO_ {
	    ok: boolean;
	    data: model.EnsureHostBackupResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_EnsureHostBackupResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.EnsureHostBackupResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_EnvApplyResultDO_ {
	    ok: boolean;
	    data: model.EnvApplyResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_EnvApplyResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.EnvApplyResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_EnvPresetDO_ {
	    ok: boolean;
	    data: model.EnvPresetDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_EnvPresetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.EnvPresetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ExportResultDO_ {
	    ok: boolean;
	    data: model.ExportResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ExportResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ExportResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HTTPEnvironmentDO_ {
	    ok: boolean;
	    data: model.HTTPEnvironmentDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HTTPEnvironmentDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPEnvironmentDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HTTPFolderDO_ {
	    ok: boolean;
	    data: model.HTTPFolderDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HTTPFolderDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPFolderDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HTTPResponseDO_ {
	    ok: boolean;
	    data: model.HTTPResponseDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HTTPResponseDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPResponseDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HTTPSavedRequestDO_ {
	    ok: boolean;
	    data: model.HTTPSavedRequestDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HTTPSavedRequestDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPSavedRequestDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HomePushPullResultDO_ {
	    ok: boolean;
	    data: model.HomePushPullResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HomePushPullResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HomePushPullResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HomeStatusDO_ {
	    ok: boolean;
	    data: model.HomeStatusDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HomeStatusDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HomeStatusDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HomeSyncResultDO_ {
	    ok: boolean;
	    data: model.HomeSyncResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HomeSyncResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HomeSyncResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HostHealthReportDO_ {
	    ok: boolean;
	    data: model.HostHealthReportDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HostHealthReportDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HostHealthReportDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HostMemoryBookDO_ {
	    ok: boolean;
	    data: model.HostMemoryBookDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HostMemoryBookDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HostMemoryBookDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_HostProjectDO_ {
	    ok: boolean;
	    data: model.HostProjectDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_HostProjectDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HostProjectDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_LocalDirResultDO_ {
	    ok: boolean;
	    data: model.LocalDirResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_LocalDirResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LocalDirResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_LocalPortKillResultDO_ {
	    ok: boolean;
	    data: model.LocalPortKillResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_LocalPortKillResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LocalPortKillResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_LogFetchResultDO_ {
	    ok: boolean;
	    data: model.LogFetchResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_LogFetchResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LogFetchResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_LogSourceDO_ {
	    ok: boolean;
	    data: model.LogSourceDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_LogSourceDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LogSourceDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_MCPCallLogDO_ {
	    ok: boolean;
	    data: model.MCPCallLogDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_MCPCallLogDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPCallLogDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_MCPStatusDO_ {
	    ok: boolean;
	    data: model.MCPStatusDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_MCPStatusDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPStatusDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_MCPWriteAllowDO_ {
	    ok: boolean;
	    data: model.MCPWriteAllowDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_MCPWriteAllowDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPWriteAllowDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_NoteDO_ {
	    ok: boolean;
	    data: model.NoteDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_NoteDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NoteDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_NotebookAssetDO_ {
	    ok: boolean;
	    data: model.NotebookAssetDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_NotebookAssetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NotebookAssetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_NotebookGroupDO_ {
	    ok: boolean;
	    data: model.NotebookGroupDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_NotebookGroupDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NotebookGroupDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_NotebookUIDO_ {
	    ok: boolean;
	    data: model.NotebookUIDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_NotebookUIDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NotebookUIDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_OSSMonitorDO_ {
	    ok: boolean;
	    data: model.OSSMonitorDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_OSSMonitorDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.OSSMonitorDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_OpenWorkbenchProjectStageResultDO_ {
	    ok: boolean;
	    data: model.OpenWorkbenchProjectStageResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_OpenWorkbenchProjectStageResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.OpenWorkbenchProjectStageResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_QueryPageDO_ {
	    ok: boolean;
	    data: model.QueryPageDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_QueryPageDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.QueryPageDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SFTPBinaryFileDO_ {
	    ok: boolean;
	    data: model.SFTPBinaryFileDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SFTPBinaryFileDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SFTPBinaryFileDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SFTPSessionInfoDO_ {
	    ok: boolean;
	    data: model.SFTPSessionInfoDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SFTPSessionInfoDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SFTPSessionInfoDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SFTPTextFileDO_ {
	    ok: boolean;
	    data: model.SFTPTextFileDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SFTPTextFileDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SFTPTextFileDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SSHForwardActiveDO_ {
	    ok: boolean;
	    data: model.SSHForwardActiveDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SSHForwardActiveDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHForwardActiveDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SSHForwardPresetDO_ {
	    ok: boolean;
	    data: model.SSHForwardPresetDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SSHForwardPresetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHForwardPresetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SSHHostDO_ {
	    ok: boolean;
	    data: model.SSHHostDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SSHHostDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHHostDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SecurityGroupSyncResultDO_ {
	    ok: boolean;
	    data: model.SecurityGroupSyncResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SecurityGroupSyncResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SecurityGroupSyncResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SessionInfoDO_ {
	    ok: boolean;
	    data: model.SessionInfoDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SessionInfoDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SessionInfoDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SftpBookmarkDO_ {
	    ok: boolean;
	    data: model.SftpBookmarkDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SftpBookmarkDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SftpBookmarkDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_ShellHostDO_ {
	    ok: boolean;
	    data: model.ShellHostDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_ShellHostDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ShellHostDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_SuggestProjectResourcesResultDO_ {
	    ok: boolean;
	    data: model.SuggestProjectResourcesResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_SuggestProjectResourcesResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SuggestProjectResourcesResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TableDataPageDO_ {
	    ok: boolean;
	    data: model.TableDataPageDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TableDataPageDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TableDataPageDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TaskBoardItemDO_ {
	    ok: boolean;
	    data: model.TaskBoardItemDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TaskBoardItemDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TaskBoardItemDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TaskRunDetailDO_ {
	    ok: boolean;
	    data: model.TaskRunDetailDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TaskRunDetailDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TaskRunDetailDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TerminalCwdDO_ {
	    ok: boolean;
	    data: model.TerminalCwdDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TerminalCwdDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TerminalCwdDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TerminalSessionInfoDO_ {
	    ok: boolean;
	    data: model.TerminalSessionInfoDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TerminalSessionInfoDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TerminalSessionInfoDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TransferConflictDO_ {
	    ok: boolean;
	    data: model.TransferConflictDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TransferConflictDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TransferConflictDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_TransferResultDO_ {
	    ok: boolean;
	    data: model.TransferResultDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_TransferResultDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TransferResultDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_VersionDO_ {
	    ok: boolean;
	    data: model.VersionDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_VersionDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.VersionDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_WorkbenchProjectDO_ {
	    ok: boolean;
	    data: model.WorkbenchProjectDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_WorkbenchProjectDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.WorkbenchProjectDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_model_WorkflowDO_ {
	    ok: boolean;
	    data: model.WorkflowDO;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_model_WorkflowDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.WorkflowDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_notebook_PathMutation_ {
	    ok: boolean;
	    data: notebook.PathMutation;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_notebook_PathMutation_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], notebook.PathMutation);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_pluginpack_BuildResult_ {
	    ok: boolean;
	    data: pluginpack.BuildResult;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_pluginpack_BuildResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], pluginpack.BuildResult);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_pluginpack_PackInfo_ {
	    ok: boolean;
	    data: pluginpack.PackInfo;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_pluginpack_PackInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], pluginpack.PackInfo);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_pluginpack_ReleaseInfo_ {
	    ok: boolean;
	    data: pluginpack.ReleaseInfo;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_pluginpack_ReleaseInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], pluginpack.ReleaseInfo);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_skill_Bundle_ {
	    ok: boolean;
	    data: skill.Bundle;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_skill_Bundle_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], skill.Bundle);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_WWorkbench_internal_skill_InstallResult_ {
	    ok: boolean;
	    data: skill.InstallResult;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_WWorkbench_internal_skill_InstallResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], skill.InstallResult);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_homeclient_MarketListing_ {
	    ok: boolean;
	    data: homeclient.MarketListing[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_homeclient_MarketListing_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], homeclient.MarketListing);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_AgentCapabilityDO_ {
	    ok: boolean;
	    data: model.AgentCapabilityDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_AgentCapabilityDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentCapabilityDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_AgentMessageDO_ {
	    ok: boolean;
	    data: model.AgentMessageDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_AgentMessageDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentMessageDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_AgentSkillDO_ {
	    ok: boolean;
	    data: model.AgentSkillDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_AgentSkillDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentSkillDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_AgentThreadDO_ {
	    ok: boolean;
	    data: model.AgentThreadDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_AgentThreadDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.AgentThreadDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_BackupPolicyDO_ {
	    ok: boolean;
	    data: model.BackupPolicyDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_BackupPolicyDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.BackupPolicyDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_BackupRunDO_ {
	    ok: boolean;
	    data: model.BackupRunDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_BackupRunDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.BackupRunDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_CloudAccountDO_ {
	    ok: boolean;
	    data: model.CloudAccountDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_CloudAccountDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.CloudAccountDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ColumnMetaDO_ {
	    ok: boolean;
	    data: model.ColumnMetaDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ColumnMetaDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ColumnMetaDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ComposeServiceDO_ {
	    ok: boolean;
	    data: model.ComposeServiceDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ComposeServiceDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ComposeServiceDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ConnectionDO_ {
	    ok: boolean;
	    data: model.ConnectionDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ConnectionDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ConnectionDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ContainerDO_ {
	    ok: boolean;
	    data: model.ContainerDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ContainerDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ContainerDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_DesktopAppGrantDO_ {
	    ok: boolean;
	    data: model.DesktopAppGrantDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_DesktopAppGrantDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.DesktopAppGrantDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_DockerContextDO_ {
	    ok: boolean;
	    data: model.DockerContextDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_DockerContextDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.DockerContextDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_DockerImageDO_ {
	    ok: boolean;
	    data: model.DockerImageDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_DockerImageDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.DockerImageDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ECSInstanceDO_ {
	    ok: boolean;
	    data: model.ECSInstanceDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ECSInstanceDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ECSInstanceDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_EnvPresetDO_ {
	    ok: boolean;
	    data: model.EnvPresetDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_EnvPresetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.EnvPresetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_FileEntryDO_ {
	    ok: boolean;
	    data: model.FileEntryDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_FileEntryDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.FileEntryDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_HTTPEnvironmentDO_ {
	    ok: boolean;
	    data: model.HTTPEnvironmentDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_HTTPEnvironmentDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPEnvironmentDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_HTTPFolderDO_ {
	    ok: boolean;
	    data: model.HTTPFolderDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_HTTPFolderDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPFolderDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_HTTPSavedRequestDO_ {
	    ok: boolean;
	    data: model.HTTPSavedRequestDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_HTTPSavedRequestDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HTTPSavedRequestDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_HostProjectDO_ {
	    ok: boolean;
	    data: model.HostProjectDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_HostProjectDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.HostProjectDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_IndexMetaDO_ {
	    ok: boolean;
	    data: model.IndexMetaDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_IndexMetaDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.IndexMetaDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_LocalPortProcessDO_ {
	    ok: boolean;
	    data: model.LocalPortProcessDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_LocalPortProcessDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LocalPortProcessDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_LogSourceDO_ {
	    ok: boolean;
	    data: model.LogSourceDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_LogSourceDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.LogSourceDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_MCPCallLogDO_ {
	    ok: boolean;
	    data: model.MCPCallLogDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_MCPCallLogDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPCallLogDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_MCPTrustOpDO_ {
	    ok: boolean;
	    data: model.MCPTrustOpDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_MCPTrustOpDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPTrustOpDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_MCPWriteAllowDO_ {
	    ok: boolean;
	    data: model.MCPWriteAllowDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_MCPWriteAllowDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.MCPWriteAllowDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_NoteSummaryDO_ {
	    ok: boolean;
	    data: model.NoteSummaryDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_NoteSummaryDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NoteSummaryDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_NotebookAssetDO_ {
	    ok: boolean;
	    data: model.NotebookAssetDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_NotebookAssetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NotebookAssetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_NotebookGroupDO_ {
	    ok: boolean;
	    data: model.NotebookGroupDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_NotebookGroupDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.NotebookGroupDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ObjectTreeNodeDO_ {
	    ok: boolean;
	    data: model.ObjectTreeNodeDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ObjectTreeNodeDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ObjectTreeNodeDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ProjectEnvHintDO_ {
	    ok: boolean;
	    data: model.ProjectEnvHintDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ProjectEnvHintDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ProjectEnvHintDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_QueryHistoryDO_ {
	    ok: boolean;
	    data: model.QueryHistoryDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_QueryHistoryDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.QueryHistoryDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_RuntimeDO_ {
	    ok: boolean;
	    data: model.RuntimeDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_RuntimeDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.RuntimeDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_RuntimeVersionDO_ {
	    ok: boolean;
	    data: model.RuntimeVersionDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_RuntimeVersionDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.RuntimeVersionDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_SSHForwardActiveDO_ {
	    ok: boolean;
	    data: model.SSHForwardActiveDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_SSHForwardActiveDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHForwardActiveDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_SSHForwardPresetDO_ {
	    ok: boolean;
	    data: model.SSHForwardPresetDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_SSHForwardPresetDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHForwardPresetDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_SSHHostDO_ {
	    ok: boolean;
	    data: model.SSHHostDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_SSHHostDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SSHHostDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_SftpBookmarkDO_ {
	    ok: boolean;
	    data: model.SftpBookmarkDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_SftpBookmarkDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.SftpBookmarkDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_ShellHostDO_ {
	    ok: boolean;
	    data: model.ShellHostDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_ShellHostDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.ShellHostDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_TaskBoardItemDO_ {
	    ok: boolean;
	    data: model.TaskBoardItemDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_TaskBoardItemDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TaskBoardItemDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_TaskRunDO_ {
	    ok: boolean;
	    data: model.TaskRunDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_TaskRunDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.TaskRunDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_WorkbenchProjectDO_ {
	    ok: boolean;
	    data: model.WorkbenchProjectDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_WorkbenchProjectDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.WorkbenchProjectDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_model_WorkflowDO_ {
	    ok: boolean;
	    data: model.WorkflowDO[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_model_WorkflowDO_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], model.WorkflowDO);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_pluginpack_PackInfo_ {
	    ok: boolean;
	    data: pluginpack.PackInfo[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_pluginpack_PackInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], pluginpack.PackInfo);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_pluginpack_ReleaseInfo_ {
	    ok: boolean;
	    data: pluginpack.ReleaseInfo[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_pluginpack_ReleaseInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], pluginpack.ReleaseInfo);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_skill_Package_ {
	    ok: boolean;
	    data: skill.Package[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_skill_Package_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], skill.Package);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___WWorkbench_internal_skill_ShelfCard_ {
	    ok: boolean;
	    data: skill.ShelfCard[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___WWorkbench_internal_skill_ShelfCard_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = this.convertValues(source["data"], skill.ShelfCard);
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult___string_ {
	    ok: boolean;
	    data: string[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult___string_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_bool_ {
	    ok: boolean;
	    data: boolean;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_bool_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_encoding_json_RawMessage_ {
	    ok: boolean;
	    data: number[];
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_encoding_json_RawMessage_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_int_ {
	    ok: boolean;
	    data: number;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_int_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_interface____ {
	    ok: boolean;
	    data: any;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_interface____(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_map_string_interface____ {
	    ok: boolean;
	    data: Record<string, any>;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_map_string_interface____(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_map_string_string_ {
	    ok: boolean;
	    data: Record<string, string>;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_map_string_string_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApiResult_string_ {
	    ok: boolean;
	    data: string;
	    error?: errno.AppError;
	
	    static createFrom(source: any = {}) {
	        return new ApiResult_string_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], errno.AppError);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CloseLearningEpisodeArgs {
	    episodeId: string;
	    selectedIds: string[];
	    skip: boolean;
	    intent: string;
	
	    static createFrom(source: any = {}) {
	        return new CloseLearningEpisodeArgs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.episodeId = source["episodeId"];
	        this.selectedIds = source["selectedIds"];
	        this.skip = source["skip"];
	        this.intent = source["intent"];
	    }
	}
	export class ExportCSVRequest {
	    fileName: string;
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new ExportCSVRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}
	export class ExportExcelRequest {
	    fileName: string;
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new ExportExcelRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}

}

export namespace browser {
	
	export class Status {
	    listening: boolean;
	    addr: string;
	    extensionConnected: boolean;
	    attachedTabId?: number;
	    extDir: string;
	    extVersion?: string;
	    seedVersion?: string;
	    versionMismatch?: boolean;
	    capabilities?: string[];
	    recording?: boolean;
	    recordingSession?: string;
	    lastError?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.listening = source["listening"];
	        this.addr = source["addr"];
	        this.extensionConnected = source["extensionConnected"];
	        this.attachedTabId = source["attachedTabId"];
	        this.extDir = source["extDir"];
	        this.extVersion = source["extVersion"];
	        this.seedVersion = source["seedVersion"];
	        this.versionMismatch = source["versionMismatch"];
	        this.capabilities = source["capabilities"];
	        this.recording = source["recording"];
	        this.recordingSession = source["recordingSession"];
	        this.lastError = source["lastError"];
	    }
	}

}

export namespace errno {
	
	export class AppError {
	    code: string;
	    message: string;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	        this.detail = source["detail"];
	    }
	}

}

export namespace homeclient {
	
	export class MarketListing {
	    id: string;
	    name: string;
	    version: string;
	    root: string;
	    bind: string;
	    intent: string;
	    description: string;
	    limits: string[];
	    files: string[];
	    authorId: string;
	    authorName: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new MarketListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.root = source["root"];
	        this.bind = source["bind"];
	        this.intent = source["intent"];
	        this.description = source["description"];
	        this.limits = source["limits"];
	        this.files = source["files"];
	        this.authorId = source["authorId"];
	        this.authorName = source["authorName"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

export namespace mcpserver {
	
	export class Endpoint {
	
	
	    static createFrom(source: any = {}) {
	        return new Endpoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}

}

export namespace model {
	
	export class AgentAPIConfigSaveDO {
	    apiBase: string;
	    apiKey: string;
	    model: string;
	    provider: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentAPIConfigSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.apiBase = source["apiBase"];
	        this.apiKey = source["apiKey"];
	        this.model = source["model"];
	        this.provider = source["provider"];
	    }
	}
	export class AgentCapabilityDO {
	    name: string;
	    label: string;
	    domain: string;
	    risk: string;
	    description: string;
	    enabled: boolean;
	    needsConfirm: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentCapabilityDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.label = source["label"];
	        this.domain = source["domain"];
	        this.risk = source["risk"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.needsConfirm = source["needsConfirm"];
	    }
	}
	export class AgentChatImageDO {
	    mime: string;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentChatImageDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mime = source["mime"];
	        this.data = source["data"];
	    }
	}
	export class AgentMentionDO {
	    kind: string;
	    id: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentMentionDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class AgentContextDO {
	    activeProduct: string;
	    sessionId: string;
	    connectionId: string;
	    database: string;
	    table?: string;
	    focusKind?: string;
	    focusLabel?: string;
	    tabTitle?: string;
	    openTabsBrief?: string;
	    selectionBrief?: string;
	    shellTail?: string;
	    terminalSessionId?: string;
	    hostId?: string;
	    noteId?: string;
	    mentions: AgentMentionDO[];
	    skillIds?: string[];
	    pluginPackId?: string;
	    pluginSourcePath?: string;
	    pluginRunPath?: string;
	    pluginUIBuilt?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentContextDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activeProduct = source["activeProduct"];
	        this.sessionId = source["sessionId"];
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.table = source["table"];
	        this.focusKind = source["focusKind"];
	        this.focusLabel = source["focusLabel"];
	        this.tabTitle = source["tabTitle"];
	        this.openTabsBrief = source["openTabsBrief"];
	        this.selectionBrief = source["selectionBrief"];
	        this.shellTail = source["shellTail"];
	        this.terminalSessionId = source["terminalSessionId"];
	        this.hostId = source["hostId"];
	        this.noteId = source["noteId"];
	        this.mentions = this.convertValues(source["mentions"], AgentMentionDO);
	        this.skillIds = source["skillIds"];
	        this.pluginPackId = source["pluginPackId"];
	        this.pluginSourcePath = source["pluginSourcePath"];
	        this.pluginRunPath = source["pluginRunPath"];
	        this.pluginUIBuilt = source["pluginUIBuilt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AgentChatRequestDO {
	    threadId: string;
	    message: string;
	    images?: AgentChatImageDO[];
	    mode?: string;
	    skillIds?: string[];
	    context: AgentContextDO;
	
	    static createFrom(source: any = {}) {
	        return new AgentChatRequestDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.threadId = source["threadId"];
	        this.message = source["message"];
	        this.images = this.convertValues(source["images"], AgentChatImageDO);
	        this.mode = source["mode"];
	        this.skillIds = source["skillIds"];
	        this.context = this.convertValues(source["context"], AgentContextDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AgentChatResultDO {
	    threadId: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentChatResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.threadId = source["threadId"];
	    }
	}
	export class AgentChoiceAnswerDO {
	    pendingId: string;
	    keys?: string[];
	    text?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentChoiceAnswerDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pendingId = source["pendingId"];
	        this.keys = source["keys"];
	        this.text = source["text"];
	    }
	}
	
	
	export class FileDiffLine {
	    kind: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new FileDiffLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.text = source["text"];
	    }
	}
	export class FileDiff {
	    path: string;
	    add: number;
	    del: number;
	    lines?: FileDiffLine[];
	
	    static createFrom(source: any = {}) {
	        return new FileDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.add = source["add"];
	        this.del = source["del"];
	        this.lines = this.convertValues(source["lines"], FileDiffLine);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AgentMessageToolDO {
	    id?: string;
	    name: string;
	    args?: string;
	    status?: string;
	    summary?: string;
	    images?: AgentChatImageDO[];
	    fileDiff?: FileDiff;
	
	    static createFrom(source: any = {}) {
	        return new AgentMessageToolDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.args = source["args"];
	        this.status = source["status"];
	        this.summary = source["summary"];
	        this.images = this.convertValues(source["images"], AgentChatImageDO);
	        this.fileDiff = this.convertValues(source["fileDiff"], FileDiff);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AgentMessageDO {
	    role: string;
	    content: string;
	    images?: AgentChatImageDO[];
	    skillIds?: string[];
	    seq?: number;
	    tools?: AgentMessageToolDO[];
	
	    static createFrom(source: any = {}) {
	        return new AgentMessageDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	        this.images = this.convertValues(source["images"], AgentChatImageDO);
	        this.skillIds = source["skillIds"];
	        this.seq = source["seq"];
	        this.tools = this.convertValues(source["tools"], AgentMessageToolDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class AgentPermissionsSaveDO {
	    allowWrite: boolean;
	    toolPermissionsJson: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentPermissionsSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.allowWrite = source["allowWrite"];
	        this.toolPermissionsJson = source["toolPermissionsJson"];
	    }
	}
	export class AgentSettingsDO {
	    apiBase: string;
	    apiKeyMask: string;
	    hasApiKey: boolean;
	    model: string;
	    provider: string;
	    allowWrite: boolean;
	    capabilities: AgentCapabilityDO[];
	    unavailableNote: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSettingsDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.apiBase = source["apiBase"];
	        this.apiKeyMask = source["apiKeyMask"];
	        this.hasApiKey = source["hasApiKey"];
	        this.model = source["model"];
	        this.provider = source["provider"];
	        this.allowWrite = source["allowWrite"];
	        this.capabilities = this.convertValues(source["capabilities"], AgentCapabilityDO);
	        this.unavailableNote = source["unavailableNote"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AgentSettingsSaveDO {
	    apiBase: string;
	    apiKey: string;
	    model: string;
	    provider: string;
	    allowWrite: boolean;
	    toolPermissionsJson: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSettingsSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.apiBase = source["apiBase"];
	        this.apiKey = source["apiKey"];
	        this.model = source["model"];
	        this.provider = source["provider"];
	        this.allowWrite = source["allowWrite"];
	        this.toolPermissionsJson = source["toolPermissionsJson"];
	    }
	}
	export class AgentSkillCreateDO {
	    id: string;
	    name: string;
	    description: string;
	    content?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillCreateDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.content = source["content"];
	    }
	}
	export class AgentSkillDO {
	    id: string;
	    name: string;
	    description: string;
	    enabled: boolean;
	    globs?: string[];
	    builtin: boolean;
	    content?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.globs = source["globs"];
	        this.builtin = source["builtin"];
	        this.content = source["content"];
	    }
	}
	export class AgentSkillEnabledDO {
	    id: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillEnabledDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.enabled = source["enabled"];
	    }
	}
	export class AgentSkillFileSaveDO {
	    path: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillFileSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.content = source["content"];
	    }
	}
	export class AgentSkillPublishDO {
	    id: string;
	    name: string;
	    description: string;
	    content: string;
	    globs?: string[];
	    noteId?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillPublishDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.content = source["content"];
	        this.globs = source["globs"];
	        this.noteId = source["noteId"];
	    }
	}
	export class AgentSkillSaveDO {
	    id: string;
	    content: string;
	    name?: string;
	    description?: string;
	    globs?: string[];
	    updateContent: boolean;
	    updateGlobs: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentSkillSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.content = source["content"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.globs = source["globs"];
	        this.updateContent = source["updateContent"];
	        this.updateGlobs = source["updateGlobs"];
	    }
	}
	export class AgentThreadDO {
	    id: string;
	    title: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new AgentThreadDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class AgentThreadDetailDO {
	    id: string;
	    title: string;
	    updatedAt: number;
	    context: AgentContextDO;
	
	    static createFrom(source: any = {}) {
	        return new AgentThreadDetailDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.updatedAt = source["updatedAt"];
	        this.context = this.convertValues(source["context"], AgentContextDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BackupPolicyDO {
	    id: string;
	    name: string;
	    kind: string;
	    sshHostId: string;
	    connectionId: string;
	    path: string;
	    destRoot: string;
	    beforeWrite: boolean;
	    retainDays: number;
	    retainCount: number;
	    cronExpr: string;
	    enabled: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupPolicyDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.sshHostId = source["sshHostId"];
	        this.connectionId = source["connectionId"];
	        this.path = source["path"];
	        this.destRoot = source["destRoot"];
	        this.beforeWrite = source["beforeWrite"];
	        this.retainDays = source["retainDays"];
	        this.retainCount = source["retainCount"];
	        this.cronExpr = source["cronExpr"];
	        this.enabled = source["enabled"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class BackupRunDO {
	    id: string;
	    policyId: string;
	    trigger: string;
	    status: string;
	    destPath: string;
	    detail: string;
	    intent: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupRunDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.policyId = source["policyId"];
	        this.trigger = source["trigger"];
	        this.status = source["status"];
	        this.destPath = source["destPath"];
	        this.detail = source["detail"];
	        this.intent = source["intent"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class BrowserExtPathDO {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserExtPathDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class CellValueDO {
	    value?: string;
	    isNull: boolean;
	    display: string;
	
	    static createFrom(source: any = {}) {
	        return new CellValueDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.isNull = source["isNull"];
	        this.display = source["display"];
	    }
	}
	export class CloudAccountDO {
	    id: string;
	    name: string;
	    provider: string;
	    accessKeyId: string;
	    accessKeySecret: string;
	    hasSecret: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new CloudAccountDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.provider = source["provider"];
	        this.accessKeyId = source["accessKeyId"];
	        this.accessKeySecret = source["accessKeySecret"];
	        this.hasSecret = source["hasSecret"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ColumnMetaDO {
	    name: string;
	    dataType: string;
	    columnType: string;
	    nullable: boolean;
	    isPrimaryKey: boolean;
	    extra: string;
	    defaultValue?: string;
	    comment: string;
	    editable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ColumnMetaDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.dataType = source["dataType"];
	        this.columnType = source["columnType"];
	        this.nullable = source["nullable"];
	        this.isPrimaryKey = source["isPrimaryKey"];
	        this.extra = source["extra"];
	        this.defaultValue = source["defaultValue"];
	        this.comment = source["comment"];
	        this.editable = source["editable"];
	    }
	}
	export class ComposeLogsDO {
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new ComposeLogsDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	    }
	}
	export class ComposeServiceDO {
	    name: string;
	    service: string;
	    image: string;
	    state: string;
	    status: string;
	    ports: string;
	    containerId: string;
	
	    static createFrom(source: any = {}) {
	        return new ComposeServiceDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.service = source["service"];
	        this.image = source["image"];
	        this.state = source["state"];
	        this.status = source["status"];
	        this.ports = source["ports"];
	        this.containerId = source["containerId"];
	    }
	}
	export class CursorStageRuleDO {
	    path?: string;
	    written: boolean;
	    skipped?: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new CursorStageRuleDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.written = source["written"];
	        this.skipped = source["skipped"];
	        this.error = source["error"];
	    }
	}
	export class ProjectResourceSuggestionDO {
	    kind: string;
	    id: string;
	    label: string;
	    score: number;
	    reason: string;
	    alreadyLinked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProjectResourceSuggestionDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.label = source["label"];
	        this.score = source["score"];
	        this.reason = source["reason"];
	        this.alreadyLinked = source["alreadyLinked"];
	    }
	}
	export class WorkbenchProjectLinkDO {
	    kind: string;
	    id: string;
	    label?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchProjectLinkDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class WorkbenchProjectDO {
	    id: string;
	    name: string;
	    localPath: string;
	    gitRemote?: string;
	    links: WorkbenchProjectLinkDO[];
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchProjectDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.localPath = source["localPath"];
	        this.gitRemote = source["gitRemote"];
	        this.links = this.convertValues(source["links"], WorkbenchProjectLinkDO);
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConfigureProjectResourcesResultDO {
	    project: WorkbenchProjectDO;
	    added: ProjectResourceSuggestionDO[];
	    skipped?: ProjectResourceSuggestionDO[];
	    suggested?: ProjectResourceSuggestionDO[];
	    cursorStageRule?: CursorStageRuleDO;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureProjectResourcesResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], WorkbenchProjectDO);
	        this.added = this.convertValues(source["added"], ProjectResourceSuggestionDO);
	        this.skipped = this.convertValues(source["skipped"], ProjectResourceSuggestionDO);
	        this.suggested = this.convertValues(source["suggested"], ProjectResourceSuggestionDO);
	        this.cursorStageRule = this.convertValues(source["cursorStageRule"], CursorStageRuleDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConnectionDO {
	    id: string;
	    name: string;
	    group: string;
	    dbType: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    database: string;
	    charset: string;
	    sshEnabled: boolean;
	    sshHostId: string;
	    sshHost: string;
	    sshPort: number;
	    sshUser: string;
	    sshKeyPath: string;
	    sshPassword: string;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.group = source["group"];
	        this.dbType = source["dbType"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.database = source["database"];
	        this.charset = source["charset"];
	        this.sshEnabled = source["sshEnabled"];
	        this.sshHostId = source["sshHostId"];
	        this.sshHost = source["sshHost"];
	        this.sshPort = source["sshPort"];
	        this.sshUser = source["sshUser"];
	        this.sshKeyPath = source["sshKeyPath"];
	        this.sshPassword = source["sshPassword"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ContainerMountDO {
	    type: string;
	    name: string;
	    source: string;
	    destination: string;
	    mode: string;
	    rw: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContainerMountDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.name = source["name"];
	        this.source = source["source"];
	        this.destination = source["destination"];
	        this.mode = source["mode"];
	        this.rw = source["rw"];
	    }
	}
	export class ContainerPortMappingDO {
	    hostPort: number;
	    containerPort: number;
	    protocol: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerPortMappingDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostPort = source["hostPort"];
	        this.containerPort = source["containerPort"];
	        this.protocol = source["protocol"];
	    }
	}
	export class ContainerDO {
	    id: string;
	    shortId: string;
	    name: string;
	    image: string;
	    state: string;
	    status: string;
	    ports: string;
	    portMappings: ContainerPortMappingDO[];
	    mounts: ContainerMountDO[];
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ContainerDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.shortId = source["shortId"];
	        this.name = source["name"];
	        this.image = source["image"];
	        this.state = source["state"];
	        this.status = source["status"];
	        this.ports = source["ports"];
	        this.portMappings = this.convertValues(source["portMappings"], ContainerPortMappingDO);
	        this.mounts = this.convertValues(source["mounts"], ContainerMountDO);
	        this.createdAt = source["createdAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContainerDatabaseLinkDO {
	    dbType: string;
	    name: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    database: string;
	    sshEnabled: boolean;
	    sshHostId: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerDatabaseLinkDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dbType = source["dbType"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.database = source["database"];
	        this.sshEnabled = source["sshEnabled"];
	        this.sshHostId = source["sshHostId"];
	    }
	}
	export class ContainerEnvVarDO {
	    key: string;
	    value: string;
	    highlight: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContainerEnvVarDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.highlight = source["highlight"];
	    }
	}
	export class ContainerEnvDO {
	    vars: ContainerEnvVarDO[];
	
	    static createFrom(source: any = {}) {
	        return new ContainerEnvDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.vars = this.convertValues(source["vars"], ContainerEnvVarDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContainerEnvKVDO {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerEnvKVDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	
	export class ContainerLogsDO {
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerLogsDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	    }
	}
	
	
	export class ContainerRunDO {
	    image: string;
	    name: string;
	    ports: ContainerPortMappingDO[];
	    env: ContainerEnvKVDO[];
	    restart: string;
	    autoStart: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContainerRunDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image = source["image"];
	        this.name = source["name"];
	        this.ports = this.convertValues(source["ports"], ContainerPortMappingDO);
	        this.env = this.convertValues(source["env"], ContainerEnvKVDO);
	        this.restart = source["restart"];
	        this.autoStart = source["autoStart"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContainerRunEnvFieldDO {
	    key: string;
	    placeholder: string;
	    required: boolean;
	    secret: boolean;
	    default: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerRunEnvFieldDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.placeholder = source["placeholder"];
	        this.required = source["required"];
	        this.secret = source["secret"];
	        this.default = source["default"];
	    }
	}
	export class ContainerRunPresetDO {
	    image: string;
	    name: string;
	    ports: ContainerPortMappingDO[];
	    envFields: ContainerRunEnvFieldDO[];
	    restart: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerRunPresetDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image = source["image"];
	        this.name = source["name"];
	        this.ports = this.convertValues(source["ports"], ContainerPortMappingDO);
	        this.envFields = this.convertValues(source["envFields"], ContainerRunEnvFieldDO);
	        this.restart = source["restart"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContainerShellDO {
	    mode: string;
	    hostId: string;
	    contextId: string;
	    containerId: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerShellDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.hostId = source["hostId"];
	        this.contextId = source["contextId"];
	        this.containerId = source["containerId"];
	        this.command = source["command"];
	    }
	}
	export class ContainerUpdateDO {
	    ports: ContainerPortMappingDO[];
	    mounts: ContainerMountDO[];
	
	    static createFrom(source: any = {}) {
	        return new ContainerUpdateDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ports = this.convertValues(source["ports"], ContainerPortMappingDO);
	        this.mounts = this.convertValues(source["mounts"], ContainerMountDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContextBillItemDO {
	    id: string;
	    text: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new ContextBillItemDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.at = source["at"];
	    }
	}
	export class ContextBillDO {
	    projectId: string;
	    focus?: string;
	    pins: ContextBillItemDO[];
	    asides: ContextBillItemDO[];
	
	    static createFrom(source: any = {}) {
	        return new ContextBillDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.focus = source["focus"];
	        this.pins = this.convertValues(source["pins"], ContextBillItemDO);
	        this.asides = this.convertValues(source["asides"], ContextBillItemDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CursorCloudConfigSaveDO {
	    redisUrl: string;
	    workerEnabled: boolean;
	    stream: string;
	    group: string;
	    clearRedis?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CursorCloudConfigSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.redisUrl = source["redisUrl"];
	        this.workerEnabled = source["workerEnabled"];
	        this.stream = source["stream"];
	        this.group = source["group"];
	        this.clearRedis = source["clearRedis"];
	    }
	}
	export class CursorCloudStatusDO {
	    mode: string;
	    redisUrl?: string;
	    connected: boolean;
	    workerEnabled: boolean;
	    workerRunning: boolean;
	    stream?: string;
	    group?: string;
	    deviceId?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new CursorCloudStatusDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.redisUrl = source["redisUrl"];
	        this.connected = source["connected"];
	        this.workerEnabled = source["workerEnabled"];
	        this.workerRunning = source["workerRunning"];
	        this.stream = source["stream"];
	        this.group = source["group"];
	        this.deviceId = source["deviceId"];
	        this.error = source["error"];
	    }
	}
	
	export class CursorStageRuleProjectDO {
	    projectId?: string;
	    projectName?: string;
	    localPath?: string;
	    path?: string;
	    written: boolean;
	    skipped?: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new CursorStageRuleProjectDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.projectName = source["projectName"];
	        this.localPath = source["localPath"];
	        this.path = source["path"];
	        this.written = source["written"];
	        this.skipped = source["skipped"];
	        this.error = source["error"];
	    }
	}
	export class DDLResultDO {
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new DDLResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	    }
	}
	export class DesktopAppGrantDO {
	    key: string;
	    name: string;
	    level: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new DesktopAppGrantDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.level = source["level"];
	        this.at = source["at"];
	    }
	}
	export class DockerContextDO {
	    id: string;
	    name: string;
	    kind: string;
	    endpoint: string;
	    sshHostId: string;
	    connected: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DockerContextDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.endpoint = source["endpoint"];
	        this.sshHostId = source["sshHostId"];
	        this.connected = source["connected"];
	    }
	}
	export class DockerImageDO {
	    id: string;
	    shortId: string;
	    tags: string;
	    size: number;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new DockerImageDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.shortId = source["shortId"];
	        this.tags = source["tags"];
	        this.size = source["size"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ECSInstanceDO {
	    instanceId: string;
	    name: string;
	    status: string;
	    publicIp: string;
	    privateIp: string;
	
	    static createFrom(source: any = {}) {
	        return new ECSInstanceDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.instanceId = source["instanceId"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.publicIp = source["publicIp"];
	        this.privateIp = source["privateIp"];
	    }
	}
	export class ECSMetricPointDO {
	    timestamp: number;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new ECSMetricPointDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.value = source["value"];
	    }
	}
	export class ECSMetricSeriesDO {
	    metric: string;
	    unit: string;
	    latest: number;
	    points: ECSMetricPointDO[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ECSMetricSeriesDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.metric = source["metric"];
	        this.unit = source["unit"];
	        this.latest = source["latest"];
	        this.points = this.convertValues(source["points"], ECSMetricPointDO);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ECSMonitorDO {
	    instanceId: string;
	    region: string;
	    fetchedAt: number;
	    windowHours: number;
	    series: ECSMetricSeriesDO[];
	    hint: string;
	
	    static createFrom(source: any = {}) {
	        return new ECSMonitorDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.instanceId = source["instanceId"];
	        this.region = source["region"];
	        this.fetchedAt = source["fetchedAt"];
	        this.windowHours = source["windowHours"];
	        this.series = this.convertValues(source["series"], ECSMetricSeriesDO);
	        this.hint = source["hint"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EnsureCursorStageRulesResultDO {
	    results: CursorStageRuleProjectDO[];
	    nOk: number;
	    nSkip: number;
	    nErr: number;
	
	    static createFrom(source: any = {}) {
	        return new EnsureCursorStageRulesResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], CursorStageRuleProjectDO);
	        this.nOk = source["nOk"];
	        this.nSkip = source["nSkip"];
	        this.nErr = source["nErr"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HostHealthFindingDO {
	    id: string;
	    severity: string;
	    kind: string;
	    title: string;
	    detail: string;
	    suggestKind: string;
	    path: string;
	    connectionId: string;
	    fixable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HostHealthFindingDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.severity = source["severity"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.suggestKind = source["suggestKind"];
	        this.path = source["path"];
	        this.connectionId = source["connectionId"];
	        this.fixable = source["fixable"];
	    }
	}
	export class HostHealthReportDO {
	    sshHostId: string;
	    workDir: string;
	    hostLabel: string;
	    scannedAt: number;
	    score: number;
	    summary: string;
	    diskBrief: string;
	    findings: HostHealthFindingDO[];
	    policyCount: number;
	    coveredCount: number;
	    fixableCount: number;
	
	    static createFrom(source: any = {}) {
	        return new HostHealthReportDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sshHostId = source["sshHostId"];
	        this.workDir = source["workDir"];
	        this.hostLabel = source["hostLabel"];
	        this.scannedAt = source["scannedAt"];
	        this.score = source["score"];
	        this.summary = source["summary"];
	        this.diskBrief = source["diskBrief"];
	        this.findings = this.convertValues(source["findings"], HostHealthFindingDO);
	        this.policyCount = source["policyCount"];
	        this.coveredCount = source["coveredCount"];
	        this.fixableCount = source["fixableCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EnsureHostBackupResultDO {
	    created: BackupPolicyDO[];
	    skipped: number;
	    report: HostHealthReportDO;
	
	    static createFrom(source: any = {}) {
	        return new EnsureHostBackupResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.created = this.convertValues(source["created"], BackupPolicyDO);
	        this.skipped = source["skipped"];
	        this.report = this.convertValues(source["report"], HostHealthReportDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EnvApplyResultDO {
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new EnvApplyResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.warnings = source["warnings"];
	    }
	}
	export class EnvPresetDO {
	    id: string;
	    name: string;
	    active: boolean;
	    runtimes: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new EnvPresetDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.active = source["active"];
	        this.runtimes = source["runtimes"];
	    }
	}
	export class ExportResultDO {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class FieldValueDO {
	    name: string;
	    value?: string;
	    isNull: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FieldValueDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.isNull = source["isNull"];
	    }
	}
	
	
	export class FileEntryDO {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    modTime: number;
	
	    static createFrom(source: any = {}) {
	        return new FileEntryDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}
	export class HTTPApiTreeLayoutDO {
	    childrenByParent: Record<string, Array<string>>;
	
	    static createFrom(source: any = {}) {
	        return new HTTPApiTreeLayoutDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.childrenByParent = source["childrenByParent"];
	    }
	}
	export class HTTPEnvironmentDO {
	    id: string;
	    name: string;
	    varsJson: string;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new HTTPEnvironmentDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.varsJson = source["varsJson"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class HTTPHeaderKVDO {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPHeaderKVDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class HTTPExecuteRequestDO {
	    method: string;
	    url: string;
	    headers: HTTPHeaderKVDO[];
	    body: string;
	    timeoutMs: number;
	    envId: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPExecuteRequestDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.method = source["method"];
	        this.url = source["url"];
	        this.headers = this.convertValues(source["headers"], HTTPHeaderKVDO);
	        this.body = source["body"];
	        this.timeoutMs = source["timeoutMs"];
	        this.envId = source["envId"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HTTPFolderDO {
	    id: string;
	    name: string;
	    parentId: string;
	    sortOrder: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new HTTPFolderDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	
	export class HTTPResponseDO {
	    statusCode: number;
	    status: string;
	    headers: HTTPHeaderKVDO[];
	    body: string;
	    elapsedMs: number;
	    truncated: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPResponseDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statusCode = source["statusCode"];
	        this.status = source["status"];
	        this.headers = this.convertValues(source["headers"], HTTPHeaderKVDO);
	        this.body = source["body"];
	        this.elapsedMs = source["elapsedMs"];
	        this.truncated = source["truncated"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HTTPSavedRequestDO {
	    id: string;
	    folderId: string;
	    name: string;
	    method: string;
	    url: string;
	    paramsJson: string;
	    headersJson: string;
	    cookiesJson: string;
	    body: string;
	    notes: string;
	    sortOrder: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new HTTPSavedRequestDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.folderId = source["folderId"];
	        this.name = source["name"];
	        this.method = source["method"];
	        this.url = source["url"];
	        this.paramsJson = source["paramsJson"];
	        this.headersJson = source["headersJson"];
	        this.cookiesJson = source["cookiesJson"];
	        this.body = source["body"];
	        this.notes = source["notes"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class HomeAuthDO {
	    username: string;
	    password: string;
	    device: string;
	
	    static createFrom(source: any = {}) {
	        return new HomeAuthDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.password = source["password"];
	        this.device = source["device"];
	    }
	}
	export class HomePushPullResultDO {
	    project: WorkbenchProjectDO;
	    docsPushed?: number;
	    docsPulled?: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new HomePushPullResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], WorkbenchProjectDO);
	        this.docsPushed = source["docsPushed"];
	        this.docsPulled = source["docsPulled"];
	        this.note = source["note"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HomeStatusDO {
	    url: string;
	    accountId: string;
	    username: string;
	    loggedIn: boolean;
	    hasToken: boolean;
	    reachable: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new HomeStatusDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.accountId = source["accountId"];
	        this.username = source["username"];
	        this.loggedIn = source["loggedIn"];
	        this.hasToken = source["hasToken"];
	        this.reachable = source["reachable"];
	        this.error = source["error"];
	    }
	}
	export class HomeSyncResultDO {
	    projects: number;
	    sshHosts: number;
	    connections: number;
	    logSources: number;
	    docs: number;
	    bytes?: number;
	    bytesGzip?: number;
	    durationMs?: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new HomeSyncResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projects = source["projects"];
	        this.sshHosts = source["sshHosts"];
	        this.connections = source["connections"];
	        this.logSources = source["logSources"];
	        this.docs = source["docs"];
	        this.bytes = source["bytes"];
	        this.bytesGzip = source["bytesGzip"];
	        this.durationMs = source["durationMs"];
	        this.note = source["note"];
	    }
	}
	
	
	export class HostMemoryBookDO {
	    sshHostId: string;
	    dirRel: string;
	    noteId: string;
	    created: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HostMemoryBookDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sshHostId = source["sshHostId"];
	        this.dirRel = source["dirRel"];
	        this.noteId = source["noteId"];
	        this.created = source["created"];
	    }
	}
	export class HostProjectDO {
	    dirRel: string;
	    name: string;
	    sshHostId: string;
	    localPath: string;
	    remotePath: string;
	    noteId: string;
	    skillNoteId?: string;
	
	    static createFrom(source: any = {}) {
	        return new HostProjectDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dirRel = source["dirRel"];
	        this.name = source["name"];
	        this.sshHostId = source["sshHostId"];
	        this.localPath = source["localPath"];
	        this.remotePath = source["remotePath"];
	        this.noteId = source["noteId"];
	        this.skillNoteId = source["skillNoteId"];
	    }
	}
	export class IndexMetaDO {
	    name: string;
	    column: string;
	    nonUnique: boolean;
	    seqInIndex: number;
	    indexType: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexMetaDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.column = source["column"];
	        this.nonUnique = source["nonUnique"];
	        this.seqInIndex = source["seqInIndex"];
	        this.indexType = source["indexType"];
	    }
	}
	export class LearningEpisodeBriefDO {
	    id: string;
	    intent?: string;
	    status: string;
	    pendingCount: number;
	    humanSummary?: string;
	    lane?: string;
	    laneReason?: string;
	
	    static createFrom(source: any = {}) {
	        return new LearningEpisodeBriefDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.intent = source["intent"];
	        this.status = source["status"];
	        this.pendingCount = source["pendingCount"];
	        this.humanSummary = source["humanSummary"];
	        this.lane = source["lane"];
	        this.laneReason = source["laneReason"];
	    }
	}
	export class LearningDigestDO {
	    projectId: string;
	    projectName?: string;
	    skillPath?: string;
	    version?: string;
	    unchanged?: boolean;
	    lessons: string[];
	    trustedOps: string[];
	    openEpisodes: LearningEpisodeBriefDO[];
	    pins?: string[];
	    focus?: string;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new LearningDigestDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.projectName = source["projectName"];
	        this.skillPath = source["skillPath"];
	        this.version = source["version"];
	        this.unchanged = source["unchanged"];
	        this.lessons = source["lessons"];
	        this.trustedOps = source["trustedOps"];
	        this.openEpisodes = this.convertValues(source["openEpisodes"], LearningEpisodeBriefDO);
	        this.pins = source["pins"];
	        this.focus = source["focus"];
	        this.note = source["note"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class LocalDirResultDO {
	    path: string;
	    entries: FileEntryDO[];
	
	    static createFrom(source: any = {}) {
	        return new LocalDirResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.entries = this.convertValues(source["entries"], FileEntryDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LocalPortProcessDO {
	    pid: number;
	    port: number;
	    name: string;
	    command: string;
	    user: string;
	    address: string;
	
	    static createFrom(source: any = {}) {
	        return new LocalPortProcessDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.port = source["port"];
	        this.name = source["name"];
	        this.command = source["command"];
	        this.user = source["user"];
	        this.address = source["address"];
	    }
	}
	export class LocalPortKillResultDO {
	    port: number;
	    force: boolean;
	    killed: LocalPortProcessDO[];
	
	    static createFrom(source: any = {}) {
	        return new LocalPortKillResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.force = source["force"];
	        this.killed = this.convertValues(source["killed"], LocalPortProcessDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class LogFetchResultDO {
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new LogFetchResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	    }
	}
	export class LogSourceDO {
	    id: string;
	    name: string;
	    sourceType: string;
	    path: string;
	    sshHostId: string;
	    dockerContextId: string;
	    containerId: string;
	    composeDir: string;
	    composeService: string;
	    tailLines: number;
	    sortOrder: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new LogSourceDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sourceType = source["sourceType"];
	        this.path = source["path"];
	        this.sshHostId = source["sshHostId"];
	        this.dockerContextId = source["dockerContextId"];
	        this.containerId = source["containerId"];
	        this.composeDir = source["composeDir"];
	        this.composeService = source["composeService"];
	        this.tailLines = source["tailLines"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class MCPAssetRef {
	    kind: string;
	    id: string;
	    label?: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPAssetRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class MCPCallLogDO {
	    id: string;
	    at: number;
	    caller: string;
	    tool: string;
	    intent: string;
	    ok: boolean;
	    error?: string;
	    durationMs: number;
	    resources?: MCPAssetRef[];
	    argsSummary?: string;
	    taskSession?: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPCallLogDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.at = source["at"];
	        this.caller = source["caller"];
	        this.tool = source["tool"];
	        this.intent = source["intent"];
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.durationMs = source["durationMs"];
	        this.resources = this.convertValues(source["resources"], MCPAssetRef);
	        this.argsSummary = source["argsSummary"];
	        this.taskSession = source["taskSession"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MCPCallLogFilter {
	    limit: number;
	    intentContains: string;
	    tool: string;
	    resourceKind: string;
	    resourceId: string;
	    caller: string;
	    since: number;
	
	    static createFrom(source: any = {}) {
	        return new MCPCallLogFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.limit = source["limit"];
	        this.intentContains = source["intentContains"];
	        this.tool = source["tool"];
	        this.resourceKind = source["resourceKind"];
	        this.resourceId = source["resourceId"];
	        this.caller = source["caller"];
	        this.since = source["since"];
	    }
	}
	export class MCPConfigSaveDO {
	    enabled: boolean;
	    addr: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPConfigSaveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.addr = source["addr"];
	    }
	}
	export class MCPStatusDO {
	    enabled: boolean;
	    configured: boolean;
	    addr: string;
	    listenAddr: string;
	    mcpUrl: string;
	    workbenchUrl: string;
	    healthUrl: string;
	    cursorQueueUrl?: string;
	    cursorQueueHomeUrl?: string;
	    homeAccessToken?: string;
	    authToken?: string;
	    cursorSnippet?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPStatusDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.configured = source["configured"];
	        this.addr = source["addr"];
	        this.listenAddr = source["listenAddr"];
	        this.mcpUrl = source["mcpUrl"];
	        this.workbenchUrl = source["workbenchUrl"];
	        this.healthUrl = source["healthUrl"];
	        this.cursorQueueUrl = source["cursorQueueUrl"];
	        this.cursorQueueHomeUrl = source["cursorQueueHomeUrl"];
	        this.homeAccessToken = source["homeAccessToken"];
	        this.authToken = source["authToken"];
	        this.cursorSnippet = source["cursorSnippet"];
	        this.error = source["error"];
	    }
	}
	export class MCPTrustOpDO {
	    tool: string;
	    hostKey: string;
	    fingerprint: string;
	    intent?: string;
	    command?: string;
	    risk?: string;
	    projectId?: string;
	    skillPath?: string;
	    summary?: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new MCPTrustOpDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.hostKey = source["hostKey"];
	        this.fingerprint = source["fingerprint"];
	        this.intent = source["intent"];
	        this.command = source["command"];
	        this.risk = source["risk"];
	        this.projectId = source["projectId"];
	        this.skillPath = source["skillPath"];
	        this.summary = source["summary"];
	        this.at = source["at"];
	    }
	}
	export class MCPWriteAllowDO {
	    hostKey: string;
	    path: string;
	    at: number;
	    kind?: string;
	
	    static createFrom(source: any = {}) {
	        return new MCPWriteAllowDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostKey = source["hostKey"];
	        this.path = source["path"];
	        this.at = source["at"];
	        this.kind = source["kind"];
	    }
	}
	export class NoteDO {
	    id: string;
	    groupId: string;
	    title: string;
	    content: string;
	    language: string;
	    role: string;
	    sshHostId: string;
	    connectionId: string;
	    sortOrder: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new NoteDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.groupId = source["groupId"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.language = source["language"];
	        this.role = source["role"];
	        this.sshHostId = source["sshHostId"];
	        this.connectionId = source["connectionId"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class NoteSummaryDO {
	    id: string;
	    groupId: string;
	    title: string;
	    language: string;
	    role: string;
	    sshHostId: string;
	    connectionId: string;
	    sortOrder: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new NoteSummaryDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.groupId = source["groupId"];
	        this.title = source["title"];
	        this.language = source["language"];
	        this.role = source["role"];
	        this.sshHostId = source["sshHostId"];
	        this.connectionId = source["connectionId"];
	        this.sortOrder = source["sortOrder"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class NotebookAssetDO {
	    id: string;
	    noteId: string;
	    name: string;
	    mime: string;
	    url: string;
	    markdown: string;
	    isImage: boolean;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new NotebookAssetDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.noteId = source["noteId"];
	        this.name = source["name"];
	        this.mime = source["mime"];
	        this.url = source["url"];
	        this.markdown = source["markdown"];
	        this.isImage = source["isImage"];
	        this.size = source["size"];
	    }
	}
	export class NotebookAssetUploadDO {
	    noteId: string;
	    name: string;
	    mime: string;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new NotebookAssetUploadDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.name = source["name"];
	        this.mime = source["mime"];
	        this.data = source["data"];
	    }
	}
	export class NotebookGroupDO {
	    id: string;
	    name: string;
	    parentId: string;
	    sortOrder: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new NotebookGroupDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class NotebookLayoutDO {
	    groupOrder: string[];
	    notesByGroup: Record<string, Array<string>>;
	
	    static createFrom(source: any = {}) {
	        return new NotebookLayoutDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupOrder = source["groupOrder"];
	        this.notesByGroup = source["notesByGroup"];
	    }
	}
	export class NotebookUIDO {
	    openTabIds: string[];
	    activeTabId: string;
	
	    static createFrom(source: any = {}) {
	        return new NotebookUIDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.openTabIds = source["openTabIds"];
	        this.activeTabId = source["activeTabId"];
	    }
	}
	export class OSSMonitorDO {
	    region: string;
	    buckets: string[];
	    fetchedAt: number;
	    windowHours: number;
	    series: ECSMetricSeriesDO[];
	    hint: string;
	
	    static createFrom(source: any = {}) {
	        return new OSSMonitorDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.region = source["region"];
	        this.buckets = source["buckets"];
	        this.fetchedAt = source["fetchedAt"];
	        this.windowHours = source["windowHours"];
	        this.series = this.convertValues(source["series"], ECSMetricSeriesDO);
	        this.hint = source["hint"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ObjectTreeNodeDO {
	    id: string;
	    label: string;
	    nodeType: string;
	    database?: string;
	    table?: string;
	    children?: ObjectTreeNodeDO[];
	    lazy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ObjectTreeNodeDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.nodeType = source["nodeType"];
	        this.database = source["database"];
	        this.table = source["table"];
	        this.children = this.convertValues(source["children"], ObjectTreeNodeDO);
	        this.lazy = source["lazy"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProjectCursorSyncSummaryDO {
	    ok: boolean;
	    nSynced: number;
	    noteIds?: string[];
	    error?: string;
	    skipped?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProjectCursorSyncSummaryDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.nSynced = source["nSynced"];
	        this.noteIds = source["noteIds"];
	        this.error = source["error"];
	        this.skipped = source["skipped"];
	    }
	}
	export class OpenWorkbenchProjectStageResultDO {
	    project: WorkbenchProjectDO;
	    created: boolean;
	    source?: string;
	    sshHostIds: string[];
	    sshHostIdsOmitted?: number;
	    cursorStageRule?: CursorStageRuleDO;
	    cursorSync?: ProjectCursorSyncSummaryDO;
	    learningDigest?: LearningDigestDO;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new OpenWorkbenchProjectStageResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], WorkbenchProjectDO);
	        this.created = source["created"];
	        this.source = source["source"];
	        this.sshHostIds = source["sshHostIds"];
	        this.sshHostIdsOmitted = source["sshHostIdsOmitted"];
	        this.cursorStageRule = this.convertValues(source["cursorStageRule"], CursorStageRuleDO);
	        this.cursorSync = this.convertValues(source["cursorSync"], ProjectCursorSyncSummaryDO);
	        this.learningDigest = this.convertValues(source["learningDigest"], LearningDigestDO);
	        this.note = source["note"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProjectEnvHintDO {
	    path: string;
	    hints: string[];
	    suggested: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new ProjectEnvHintDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.hints = source["hints"];
	        this.suggested = source["suggested"];
	    }
	}
	
	export class QueryHistoryDO {
	    id: string;
	    connectionId: string;
	    database: string;
	    sql: string;
	    executedAt: number;
	    elapsedMs: number;
	    success: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QueryHistoryDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.sql = source["sql"];
	        this.executedAt = source["executedAt"];
	        this.elapsedMs = source["elapsedMs"];
	        this.success = source["success"];
	    }
	}
	export class QueryRowDO {
	    cells: CellValueDO[];
	
	    static createFrom(source: any = {}) {
	        return new QueryRowDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cells = this.convertValues(source["cells"], CellValueDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class QueryPageDO {
	    columns: ColumnMetaDO[];
	    rows: QueryRowDO[];
	    page: number;
	    pageSize: number;
	    total: number;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new QueryPageDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = this.convertValues(source["columns"], ColumnMetaDO);
	        this.rows = this.convertValues(source["rows"], QueryRowDO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	        this.elapsedMs = source["elapsedMs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RowMutationDO {
	    rowId: string;
	    fields: FieldValueDO[];
	    oldPk?: FieldValueDO[];
	
	    static createFrom(source: any = {}) {
	        return new RowMutationDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rowId = source["rowId"];
	        this.fields = this.convertValues(source["fields"], FieldValueDO);
	        this.oldPk = this.convertValues(source["oldPk"], FieldValueDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RowMutationBatchDO {
	    inserts: RowMutationDO[];
	    updates: RowMutationDO[];
	    deletes: RowMutationDO[];
	
	    static createFrom(source: any = {}) {
	        return new RowMutationBatchDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inserts = this.convertValues(source["inserts"], RowMutationDO);
	        this.updates = this.convertValues(source["updates"], RowMutationDO);
	        this.deletes = this.convertValues(source["deletes"], RowMutationDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RuntimeDO {
	    lang: string;
	    label: string;
	    version: string;
	    manager: string;
	    managerLabel: string;
	    binary: string;
	    available: boolean;
	    canInstall: boolean;
	    needsManager: boolean;
	    canInstallManager: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lang = source["lang"];
	        this.label = source["label"];
	        this.version = source["version"];
	        this.manager = source["manager"];
	        this.managerLabel = source["managerLabel"];
	        this.binary = source["binary"];
	        this.available = source["available"];
	        this.canInstall = source["canInstall"];
	        this.needsManager = source["needsManager"];
	        this.canInstallManager = source["canInstallManager"];
	    }
	}
	export class RuntimeVersionDO {
	    version: string;
	    label: string;
	    formula: string;
	    installed: boolean;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeVersionDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.label = source["label"];
	        this.formula = source["formula"];
	        this.installed = source["installed"];
	        this.active = source["active"];
	    }
	}
	export class SFTPBinaryFileDO {
	    path: string;
	    name: string;
	    mime: string;
	    content: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new SFTPBinaryFileDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.mime = source["mime"];
	        this.content = source["content"];
	        this.size = source["size"];
	    }
	}
	export class SFTPSessionInfoDO {
	    sessionId: string;
	    hostId: string;
	    title: string;
	    reused?: boolean;
	    dialMs?: number;
	
	    static createFrom(source: any = {}) {
	        return new SFTPSessionInfoDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.hostId = source["hostId"];
	        this.title = source["title"];
	        this.reused = source["reused"];
	        this.dialMs = source["dialMs"];
	    }
	}
	export class SFTPTextFileDO {
	    path: string;
	    name: string;
	    content: string;
	    size: number;
	    encoding: string;
	
	    static createFrom(source: any = {}) {
	        return new SFTPTextFileDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.content = source["content"];
	        this.size = source["size"];
	        this.encoding = source["encoding"];
	    }
	}
	export class SSHForwardActiveDO {
	    id: string;
	    presetId: string;
	    name: string;
	    sshHostId: string;
	    sshHostName: string;
	    localHost: string;
	    localPort: number;
	    localAddr: string;
	    remoteHost: string;
	    remotePort: number;
	    startedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new SSHForwardActiveDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.presetId = source["presetId"];
	        this.name = source["name"];
	        this.sshHostId = source["sshHostId"];
	        this.sshHostName = source["sshHostName"];
	        this.localHost = source["localHost"];
	        this.localPort = source["localPort"];
	        this.localAddr = source["localAddr"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	        this.startedAt = source["startedAt"];
	    }
	}
	export class SSHForwardPresetDO {
	    id: string;
	    name: string;
	    sshHostId: string;
	    localPort: number;
	    remoteHost: string;
	    remotePort: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new SSHForwardPresetDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sshHostId = source["sshHostId"];
	        this.localPort = source["localPort"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class SSHForwardStartDO {
	    presetId: string;
	    name: string;
	    sshHostId: string;
	    localPort: number;
	    remoteHost: string;
	    remotePort: number;
	
	    static createFrom(source: any = {}) {
	        return new SSHForwardStartDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.presetId = source["presetId"];
	        this.name = source["name"];
	        this.sshHostId = source["sshHostId"];
	        this.localPort = source["localPort"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	    }
	}
	export class SSHHostDO {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    keyPath: string;
	    hasPassword: boolean;
	    clearPassword: boolean;
	    cloudAccountId: string;
	    cloudRegion: string;
	    cloudInstanceId: string;
	    touchCloud: boolean;
	    sgSync: boolean;
	    sgId: string;
	    sgLastCidr: string;
	    sgSyncedAt: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new SSHHostDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.keyPath = source["keyPath"];
	        this.hasPassword = source["hasPassword"];
	        this.clearPassword = source["clearPassword"];
	        this.cloudAccountId = source["cloudAccountId"];
	        this.cloudRegion = source["cloudRegion"];
	        this.cloudInstanceId = source["cloudInstanceId"];
	        this.touchCloud = source["touchCloud"];
	        this.sgSync = source["sgSync"];
	        this.sgId = source["sgId"];
	        this.sgLastCidr = source["sgLastCidr"];
	        this.sgSyncedAt = source["sgSyncedAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class SecurityGroupSyncResultDO {
	    publicIp: string;
	    cidr: string;
	    securityGroupId: string;
	    port: number;
	    skipped: boolean;
	    revokedOldCidr?: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SecurityGroupSyncResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.publicIp = source["publicIp"];
	        this.cidr = source["cidr"];
	        this.securityGroupId = source["securityGroupId"];
	        this.port = source["port"];
	        this.skipped = source["skipped"];
	        this.revokedOldCidr = source["revokedOldCidr"];
	        this.message = source["message"];
	    }
	}
	export class SessionInfoDO {
	    sessionId: string;
	    connectionId: string;
	    database: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionInfoDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	    }
	}
	export class SftpBookmarkDO {
	    id: string;
	    side: string;
	    hostId: string;
	    name: string;
	    path: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new SftpBookmarkDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.side = source["side"];
	        this.hostId = source["hostId"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ShellHostDO {
	    id: string;
	    kind: string;
	    name: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    keyPath: string;
	    contextId: string;
	    containerId: string;
	    containerName: string;
	    image: string;
	    running: boolean;
	    cloudAccountId: string;
	    cloudRegion: string;
	    cloudInstanceId: string;
	    sgSync: boolean;
	    sgId: string;
	    sgLastCidr: string;
	    sgSyncedAt: number;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ShellHostDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.keyPath = source["keyPath"];
	        this.contextId = source["contextId"];
	        this.containerId = source["containerId"];
	        this.containerName = source["containerName"];
	        this.image = source["image"];
	        this.running = source["running"];
	        this.cloudAccountId = source["cloudAccountId"];
	        this.cloudRegion = source["cloudRegion"];
	        this.cloudInstanceId = source["cloudInstanceId"];
	        this.sgSync = source["sgSync"];
	        this.sgId = source["sgId"];
	        this.sgLastCidr = source["sgLastCidr"];
	        this.sgSyncedAt = source["sgSyncedAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class SuggestProjectResourcesResultDO {
	    project: WorkbenchProjectDO;
	    suggestions: ProjectResourceSuggestionDO[];
	    tokens?: string[];
	
	    static createFrom(source: any = {}) {
	        return new SuggestProjectResourcesResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], WorkbenchProjectDO);
	        this.suggestions = this.convertValues(source["suggestions"], ProjectResourceSuggestionDO);
	        this.tokens = source["tokens"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TableRowDO {
	    rowId: string;
	    values: Record<string, CellValueDO>;
	
	    static createFrom(source: any = {}) {
	        return new TableRowDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rowId = source["rowId"];
	        this.values = this.convertValues(source["values"], CellValueDO, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TableDataPageDO {
	    columns: ColumnMetaDO[];
	    rows: TableRowDO[];
	    page: number;
	    pageSize: number;
	    total: number;
	    hasPrimaryKey: boolean;
	    readOnly: boolean;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new TableDataPageDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = this.convertValues(source["columns"], ColumnMetaDO);
	        this.rows = this.convertValues(source["rows"], TableRowDO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	        this.hasPrimaryKey = source["hasPrimaryKey"];
	        this.readOnly = source["readOnly"];
	        this.elapsedMs = source["elapsedMs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TableSortDO {
	    column: string;
	    ascending: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TableSortDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.column = source["column"];
	        this.ascending = source["ascending"];
	    }
	}
	export class TableFilterDO {
	    enabled: boolean;
	    column: string;
	    operator: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new TableFilterDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.column = source["column"];
	        this.operator = source["operator"];
	        this.value = source["value"];
	    }
	}
	export class TableDataQueryDO {
	    page: number;
	    pageSize: number;
	    filters: TableFilterDO[];
	    sorts: TableSortDO[];
	
	    static createFrom(source: any = {}) {
	        return new TableDataQueryDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.filters = this.convertValues(source["filters"], TableFilterDO);
	        this.sorts = this.convertValues(source["sorts"], TableSortDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class TaskBoardItemDO {
	    id: string;
	    projectId?: string;
	    intent?: string;
	    lane: string;
	    laneLabel: string;
	    reason?: string;
	    watchdog?: string;
	    sessionIds?: string[];
	    mandate?: string;
	    pendingCount: number;
	    outputAt?: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskBoardItemDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.intent = source["intent"];
	        this.lane = source["lane"];
	        this.laneLabel = source["laneLabel"];
	        this.reason = source["reason"];
	        this.watchdog = source["watchdog"];
	        this.sessionIds = source["sessionIds"];
	        this.mandate = source["mandate"];
	        this.pendingCount = source["pendingCount"];
	        this.outputAt = source["outputAt"];
	    }
	}
	export class TaskRunDO {
	    id: string;
	    session: string;
	    title: string;
	    intent: string;
	    status: string;
	    source: string;
	    stepCount?: number;
	    startedAt: number;
	    endedAt?: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskRunDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session = source["session"];
	        this.title = source["title"];
	        this.intent = source["intent"];
	        this.status = source["status"];
	        this.source = source["source"];
	        this.stepCount = source["stepCount"];
	        this.startedAt = source["startedAt"];
	        this.endedAt = source["endedAt"];
	    }
	}
	export class TaskStepDO {
	    id: string;
	    runId: string;
	    seq: number;
	    kind?: string;
	    provider?: string;
	    tool: string;
	    action: string;
	    intent: string;
	    summary: string;
	    argsJson?: string;
	    locator?: string;
	    result?: string;
	    ok: boolean;
	    error?: string;
	    approved: boolean;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskStepDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.runId = source["runId"];
	        this.seq = source["seq"];
	        this.kind = source["kind"];
	        this.provider = source["provider"];
	        this.tool = source["tool"];
	        this.action = source["action"];
	        this.intent = source["intent"];
	        this.summary = source["summary"];
	        this.argsJson = source["argsJson"];
	        this.locator = source["locator"];
	        this.result = source["result"];
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.approved = source["approved"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class TaskRunDetailDO {
	    run: TaskRunDO;
	    steps: TaskStepDO[];
	
	    static createFrom(source: any = {}) {
	        return new TaskRunDetailDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.run = this.convertValues(source["run"], TaskRunDO);
	        this.steps = this.convertValues(source["steps"], TaskStepDO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TerminalCwdDO {
	    sessionId: string;
	    hostKey: string;
	    kind: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminalCwdDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.hostKey = source["hostKey"];
	        this.kind = source["kind"];
	        this.path = source["path"];
	    }
	}
	export class TerminalSessionInfoDO {
	    sessionId: string;
	    hostId: string;
	    title: string;
	    kind: string;
	    reused?: boolean;
	    dialMs?: number;
	
	    static createFrom(source: any = {}) {
	        return new TerminalSessionInfoDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.hostId = source["hostId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.reused = source["reused"];
	        this.dialMs = source["dialMs"];
	    }
	}
	export class TransferConflictDO {
	    hasConflict: boolean;
	    name: string;
	    sourcePath: string;
	    sourceSize: number;
	    sourceModTime: number;
	    sourceIsDir: boolean;
	    targetPath: string;
	    targetSize: number;
	    targetModTime: number;
	    targetIsDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TransferConflictDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasConflict = source["hasConflict"];
	        this.name = source["name"];
	        this.sourcePath = source["sourcePath"];
	        this.sourceSize = source["sourceSize"];
	        this.sourceModTime = source["sourceModTime"];
	        this.sourceIsDir = source["sourceIsDir"];
	        this.targetPath = source["targetPath"];
	        this.targetSize = source["targetSize"];
	        this.targetModTime = source["targetModTime"];
	        this.targetIsDir = source["targetIsDir"];
	    }
	}
	export class TransferResultDO {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new TransferResultDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class VersionDO {
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new VersionDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	    }
	}
	
	
	export class WorkflowStepDO {
	    action: string;
	    summary?: string;
	    intent?: string;
	    locator?: Record<string, any>;
	    args?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new WorkflowStepDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.summary = source["summary"];
	        this.intent = source["intent"];
	        this.locator = source["locator"];
	        this.args = source["args"];
	    }
	}
	export class WorkflowDO {
	    id: string;
	    name: string;
	    title: string;
	    description?: string;
	    intent?: string;
	    steps: WorkflowStepDO[];
	    sourceRunId?: string;
	    noteId?: string;
	    source?: string;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new WorkflowDO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.intent = source["intent"];
	        this.steps = this.convertValues(source["steps"], WorkflowStepDO);
	        this.sourceRunId = source["sourceRunId"];
	        this.noteId = source["noteId"];
	        this.source = source["source"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace notebook {
	
	export class PathMutation {
	    from: string;
	    to: string;
	
	    static createFrom(source: any = {}) {
	        return new PathMutation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	    }
	}

}

export namespace pluginpack {
	
	export class BuildResult {
	    packId: string;
	    uiDir: string;
	    entry: string;
	    uiFiles?: string[];
	    buildFingerprint: string;
	    builtAt: string;
	    releaseId?: string;
	
	    static createFrom(source: any = {}) {
	        return new BuildResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.packId = source["packId"];
	        this.uiDir = source["uiDir"];
	        this.entry = source["entry"];
	        this.uiFiles = source["uiFiles"];
	        this.buildFingerprint = source["buildFingerprint"];
	        this.builtAt = source["builtAt"];
	        this.releaseId = source["releaseId"];
	    }
	}
	export class PackInfo {
	    id: string;
	    name: string;
	    version: string;
	    enabled: boolean;
	    sourcePath: string;
	    runPath: string;
	    uiPath: string;
	    uiBuilt: boolean;
	    uiEntry?: string;
	    uiFiles?: string[];
	    buildFingerprint?: string;
	    builtAt?: string;
	    activeReleaseId?: string;
	    releaseCount?: number;
	    capabilities: string[];
	    products: string[];
	    requiresWwCap?: string;
	    hostCapVersion?: string;
	    capOk: boolean;
	    capDetail?: string;
	    manifestIssues?: string[];
	
	    static createFrom(source: any = {}) {
	        return new PackInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.enabled = source["enabled"];
	        this.sourcePath = source["sourcePath"];
	        this.runPath = source["runPath"];
	        this.uiPath = source["uiPath"];
	        this.uiBuilt = source["uiBuilt"];
	        this.uiEntry = source["uiEntry"];
	        this.uiFiles = source["uiFiles"];
	        this.buildFingerprint = source["buildFingerprint"];
	        this.builtAt = source["builtAt"];
	        this.activeReleaseId = source["activeReleaseId"];
	        this.releaseCount = source["releaseCount"];
	        this.capabilities = source["capabilities"];
	        this.products = source["products"];
	        this.requiresWwCap = source["requiresWwCap"];
	        this.hostCapVersion = source["hostCapVersion"];
	        this.capOk = source["capOk"];
	        this.capDetail = source["capDetail"];
	        this.manifestIssues = source["manifestIssues"];
	    }
	}
	export class ReleaseInfo {
	    id: string;
	    packId: string;
	    version: string;
	    createdAt: string;
	    reason: string;
	    note?: string;
	    buildFingerprint?: string;
	    hasUI: boolean;
	    active: boolean;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ReleaseInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.packId = source["packId"];
	        this.version = source["version"];
	        this.createdAt = source["createdAt"];
	        this.reason = source["reason"];
	        this.note = source["note"];
	        this.buildFingerprint = source["buildFingerprint"];
	        this.hasUI = source["hasUI"];
	        this.active = source["active"];
	        this.path = source["path"];
	    }
	}

}

export namespace skill {
	
	export class Bundle {
	    id: string;
	    name: string;
	    version: string;
	    root: string;
	    bind: string;
	    intent: string;
	    description: string;
	    limits: string[];
	    exportedAt: string;
	    files: string[];
	    sharedBy?: string;
	    sharedAt?: string;
	    bodies?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Bundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.root = source["root"];
	        this.bind = source["bind"];
	        this.intent = source["intent"];
	        this.description = source["description"];
	        this.limits = source["limits"];
	        this.exportedAt = source["exportedAt"];
	        this.files = source["files"];
	        this.sharedBy = source["sharedBy"];
	        this.sharedAt = source["sharedAt"];
	        this.bodies = source["bodies"];
	    }
	}
	export class InstallResult {
	    rel: string;
	    version: string;
	    sideBySide: boolean;
	    pinned?: string;
	    already: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InstallResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rel = source["rel"];
	        this.version = source["version"];
	        this.sideBySide = source["sideBySide"];
	        this.pinned = source["pinned"];
	        this.already = source["already"];
	    }
	}
	export class Package {
	    id: string;
	    name?: string;
	    dir?: string;
	    root?: string;
	    content?: string;
	    description?: string;
	    bind?: string;
	    intent?: string;
	    version?: string;
	    diskPath?: string;
	    assetsDir?: string;
	    noteId?: string;
	    hasSteps?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Package(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.dir = source["dir"];
	        this.root = source["root"];
	        this.content = source["content"];
	        this.description = source["description"];
	        this.bind = source["bind"];
	        this.intent = source["intent"];
	        this.version = source["version"];
	        this.diskPath = source["diskPath"];
	        this.assetsDir = source["assetsDir"];
	        this.noteId = source["noteId"];
	        this.hasSteps = source["hasSteps"];
	    }
	}
	export class ShelfCard {
	    id: string;
	    name: string;
	    version: string;
	    root: string;
	    bind: string;
	    intent: string;
	    description: string;
	    limits: string[];
	    exportedAt: string;
	    files: string[];
	    sharedBy?: string;
	    sharedAt?: string;
	    bodies?: Record<string, string>;
	    installed: boolean;
	    installedRel?: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new ShelfCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.root = source["root"];
	        this.bind = source["bind"];
	        this.intent = source["intent"];
	        this.description = source["description"];
	        this.limits = source["limits"];
	        this.exportedAt = source["exportedAt"];
	        this.files = source["files"];
	        this.sharedBy = source["sharedBy"];
	        this.sharedAt = source["sharedAt"];
	        this.bodies = source["bodies"];
	        this.installed = source["installed"];
	        this.installedRel = source["installedRel"];
	        this.state = source["state"];
	    }
	}

}

export namespace workbenchtools {
	
	export class UpdateSkillArgs {
	    name: string;
	    title: string;
	    description: string;
	    intent: string;
	    lessons: string;
	    resolve: string;
	    trustedOp: string;
	    script: string;
	    scriptLang: string;
	    resourcePaths: string[];
	    steps: model.WorkflowStepDO[];
	    sourceRunId: string;
	    replaceSteps?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateSkillArgs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.intent = source["intent"];
	        this.lessons = source["lessons"];
	        this.resolve = source["resolve"];
	        this.trustedOp = source["trustedOp"];
	        this.script = source["script"];
	        this.scriptLang = source["scriptLang"];
	        this.resourcePaths = source["resourcePaths"];
	        this.steps = this.convertValues(source["steps"], model.WorkflowStepDO);
	        this.sourceRunId = source["sourceRunId"];
	        this.replaceSteps = source["replaceSteps"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

