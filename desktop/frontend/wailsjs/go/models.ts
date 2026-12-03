export namespace apiclient {
	
	export class AssignDeliveryDriverRequest {
	    driver_id: number[];
	
	    static createFrom(source: any = {}) {
	        return new AssignDeliveryDriverRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.driver_id = source["driver_id"];
	    }
	}
	export class CancelOrderRequest {
	    reason?: string;
	    stock_action?: string;
	
	    static createFrom(source: any = {}) {
	        return new CancelOrderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reason = source["reason"];
	        this.stock_action = source["stock_action"];
	    }
	}
	export class CategoryResponse {
	    active: boolean;
	    // Go type: time
	    created_at: any;
	    id: number[];
	    name: string;
	    slug: string;
	    sort_order: number;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new CategoryResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class CreateOrderItemRequest {
	    notes?: string;
	    product_variant_id: number[];
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateOrderItemRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notes = source["notes"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity = source["quantity"];
	    }
	}
	export class OrderDeliveryAddress {
	    city: string;
	    complement?: string;
	    neighborhood: string;
	    number: string;
	    reference?: string;
	    state: string;
	    street: string;
	    zip_code: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderDeliveryAddress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.city = source["city"];
	        this.complement = source["complement"];
	        this.neighborhood = source["neighborhood"];
	        this.number = source["number"];
	        this.reference = source["reference"];
	        this.state = source["state"];
	        this.street = source["street"];
	        this.zip_code = source["zip_code"];
	    }
	}
	export class CreateAdminOrderRequest {
	    change_for_cents?: number;
	    customer_email?: string;
	    customer_id?: number[];
	    customer_name: string;
	    customer_phone?: string;
	    delivery_address?: OrderDeliveryAddress;
	    delivery_fee_cents?: number;
	    discount_cents?: number;
	    items: CreateOrderItemRequest[];
	    notes?: string;
	    origin: string;
	    payment_method: string;
	    // Go type: time
	    scheduled_for?: any;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminOrderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.change_for_cents = source["change_for_cents"];
	        this.customer_email = source["customer_email"];
	        this.customer_id = source["customer_id"];
	        this.customer_name = source["customer_name"];
	        this.customer_phone = source["customer_phone"];
	        this.delivery_address = this.convertValues(source["delivery_address"], OrderDeliveryAddress);
	        this.delivery_fee_cents = source["delivery_fee_cents"];
	        this.discount_cents = source["discount_cents"];
	        this.items = this.convertValues(source["items"], CreateOrderItemRequest);
	        this.notes = source["notes"];
	        this.origin = source["origin"];
	        this.payment_method = source["payment_method"];
	        this.scheduled_for = this.convertValues(source["scheduled_for"], null);
	        this.type = source["type"];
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
	export class CreateCategoryRequest {
	    active?: boolean;
	    name: string;
	    slug?: string;
	    sort_order?: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateCategoryRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class CreateCustomerAddressRequest {
	    city: string;
	    complement?: string;
	    is_default?: boolean;
	    neighborhood: string;
	    number: string;
	    reference?: string;
	    state: string;
	    street: string;
	    zip_code: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateCustomerAddressRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.city = source["city"];
	        this.complement = source["complement"];
	        this.is_default = source["is_default"];
	        this.neighborhood = source["neighborhood"];
	        this.number = source["number"];
	        this.reference = source["reference"];
	        this.state = source["state"];
	        this.street = source["street"];
	        this.zip_code = source["zip_code"];
	    }
	}
	export class CreateCustomerRequest {
	    email?: string;
	    name: string;
	    notes?: string;
	    phone?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateCustomerRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	    }
	}
	export class CreateDeliveryZoneRequest {
	    active?: boolean;
	    cep_end?: string;
	    cep_start?: string;
	    estimated_minutes: number;
	    fee_cents: number;
	    neighborhood: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateDeliveryZoneRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.cep_end = source["cep_end"];
	        this.cep_start = source["cep_start"];
	        this.estimated_minutes = source["estimated_minutes"];
	        this.fee_cents = source["fee_cents"];
	        this.neighborhood = source["neighborhood"];
	    }
	}
	export class CreateMaterialRequest {
	    active?: boolean;
	    initial_stock_milli?: number;
	    initial_total_cost_cents?: number;
	    min_stock_milli?: number;
	    name: string;
	    supplier_id?: number[];
	    unit: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateMaterialRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.initial_stock_milli = source["initial_stock_milli"];
	        this.initial_total_cost_cents = source["initial_total_cost_cents"];
	        this.min_stock_milli = source["min_stock_milli"];
	        this.name = source["name"];
	        this.supplier_id = source["supplier_id"];
	        this.unit = source["unit"];
	    }
	}
	
	export class CreateVariantRequest {
	    active?: boolean;
	    current_stock?: number;
	    min_stock?: number;
	    name: string;
	    price_cents: number;
	    sku?: string;
	    sort_order?: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateVariantRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.current_stock = source["current_stock"];
	        this.min_stock = source["min_stock"];
	        this.name = source["name"];
	        this.price_cents = source["price_cents"];
	        this.sku = source["sku"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class CreateProductRequest {
	    active?: boolean;
	    available_online?: boolean;
	    category_id: number[];
	    description?: string;
	    featured?: boolean;
	    name: string;
	    prep_time_minutes?: number;
	    service_type: string;
	    slug?: string;
	    sort_order?: number;
	    variants: CreateVariantRequest[];
	
	    static createFrom(source: any = {}) {
	        return new CreateProductRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.available_online = source["available_online"];
	        this.category_id = source["category_id"];
	        this.description = source["description"];
	        this.featured = source["featured"];
	        this.name = source["name"];
	        this.prep_time_minutes = source["prep_time_minutes"];
	        this.service_type = source["service_type"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	        this.variants = this.convertValues(source["variants"], CreateVariantRequest);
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
	export class CreateProductionBatchRequest {
	    notes?: string;
	    product_variant_id: number[];
	    quantity_produced: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateProductionBatchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notes = source["notes"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity_produced = source["quantity_produced"];
	    }
	}
	export class CreateStockMovementRequest {
	    adjustment_direction?: string;
	    movement_type: string;
	    quantity: number;
	    reason?: string;
	    target_id: number[];
	    target_type: string;
	    total_cost_cents?: number;
	    unit?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateStockMovementRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.adjustment_direction = source["adjustment_direction"];
	        this.movement_type = source["movement_type"];
	        this.quantity = source["quantity"];
	        this.reason = source["reason"];
	        this.target_id = source["target_id"];
	        this.target_type = source["target_type"];
	        this.total_cost_cents = source["total_cost_cents"];
	        this.unit = source["unit"];
	    }
	}
	export class StockMovementResponse {
	    balance_after: number;
	    // Go type: time
	    created_at: any;
	    created_by?: number[];
	    created_by_name: string;
	    id: number[];
	    movement_type: string;
	    order_id?: number[];
	    production_batch_id?: number[];
	    quantity_delta: number;
	    reason: string;
	    target_id: number[];
	    target_type: string;
	    total_cost_cents?: number;
	    unit_cost_cents?: number;
	
	    static createFrom(source: any = {}) {
	        return new StockMovementResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.balance_after = source["balance_after"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.created_by = source["created_by"];
	        this.created_by_name = source["created_by_name"];
	        this.id = source["id"];
	        this.movement_type = source["movement_type"];
	        this.order_id = source["order_id"];
	        this.production_batch_id = source["production_batch_id"];
	        this.quantity_delta = source["quantity_delta"];
	        this.reason = source["reason"];
	        this.target_id = source["target_id"];
	        this.target_type = source["target_type"];
	        this.total_cost_cents = source["total_cost_cents"];
	        this.unit_cost_cents = source["unit_cost_cents"];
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
	export class StockAlertItem {
	    available: number;
	    min_stock: number;
	    name: string;
	    target_id: number[];
	    target_type: string;
	    unit: string;
	
	    static createFrom(source: any = {}) {
	        return new StockAlertItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.min_stock = source["min_stock"];
	        this.name = source["name"];
	        this.target_id = source["target_id"];
	        this.target_type = source["target_type"];
	        this.unit = source["unit"];
	    }
	}
	export class CreateStockMovementResponse {
	    low_stock_alerts: StockAlertItem[];
	    movement: StockMovementResponse;
	
	    static createFrom(source: any = {}) {
	        return new CreateStockMovementResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.low_stock_alerts = this.convertValues(source["low_stock_alerts"], StockAlertItem);
	        this.movement = this.convertValues(source["movement"], StockMovementResponse);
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
	export class CreateSupplierRequest {
	    active?: boolean;
	    contact_name?: string;
	    email?: string;
	    name: string;
	    notes?: string;
	    phone?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateSupplierRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.contact_name = source["contact_name"];
	        this.email = source["email"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	    }
	}
	export class CreateUserRequest {
	    email: string;
	    name: string;
	    password: string;
	    role: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateUserRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.name = source["name"];
	        this.password = source["password"];
	        this.role = source["role"];
	    }
	}
	
	export class CustomerAddressResponse {
	    city: string;
	    complement: string;
	    // Go type: time
	    created_at: any;
	    customer_id: number[];
	    id: number[];
	    is_default: boolean;
	    neighborhood: string;
	    number: string;
	    reference: string;
	    state: string;
	    street: string;
	    // Go type: time
	    updated_at: any;
	    zip_code: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomerAddressResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.city = source["city"];
	        this.complement = source["complement"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.customer_id = source["customer_id"];
	        this.id = source["id"];
	        this.is_default = source["is_default"];
	        this.neighborhood = source["neighborhood"];
	        this.number = source["number"];
	        this.reference = source["reference"];
	        this.state = source["state"];
	        this.street = source["street"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
	        this.zip_code = source["zip_code"];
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
	export class CustomerAddressListResponse {
	    data: CustomerAddressResponse[];
	
	    static createFrom(source: any = {}) {
	        return new CustomerAddressListResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], CustomerAddressResponse);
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
	
	export class CustomerDetailResponse {
	    addresses: CustomerAddressResponse[];
	    // Go type: time
	    anonymized_at?: any;
	    // Go type: time
	    created_at: any;
	    email: string;
	    id: number[];
	    name: string;
	    notes: string;
	    phone: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new CustomerDetailResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.addresses = this.convertValues(source["addresses"], CustomerAddressResponse);
	        this.anonymized_at = this.convertValues(source["anonymized_at"], null);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.email = source["email"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class CustomerResponse {
	    // Go type: time
	    anonymized_at?: any;
	    // Go type: time
	    created_at: any;
	    email: string;
	    id: number[];
	    name: string;
	    notes: string;
	    phone: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new CustomerResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.anonymized_at = this.convertValues(source["anonymized_at"], null);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.email = source["email"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class DaySchedule {
	    close: string;
	    closed: boolean;
	    open: string;
	
	    static createFrom(source: any = {}) {
	        return new DaySchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.close = source["close"];
	        this.closed = source["closed"];
	        this.open = source["open"];
	    }
	}
	export class DeliveryQuoteRequest {
	    neighborhood?: string;
	    zip_code?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeliveryQuoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.neighborhood = source["neighborhood"];
	        this.zip_code = source["zip_code"];
	    }
	}
	export class DeliveryQuoteResponse {
	    estimated_minutes: number;
	    fee_cents: number;
	    neighborhood: string;
	    zone_id: number[];
	
	    static createFrom(source: any = {}) {
	        return new DeliveryQuoteResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.estimated_minutes = source["estimated_minutes"];
	        this.fee_cents = source["fee_cents"];
	        this.neighborhood = source["neighborhood"];
	        this.zone_id = source["zone_id"];
	    }
	}
	export class DeliveryResponse {
	    address_snapshot: OrderDeliveryAddress;
	    change_for_cents?: number;
	    // Go type: time
	    created_at: any;
	    customer_name: string;
	    customer_phone: string;
	    // Go type: time
	    delivered_at?: any;
	    delivery_zone_id?: number[];
	    // Go type: time
	    dispatched_at?: any;
	    driver_id?: number[];
	    driver_name?: string;
	    estimated_minutes?: number;
	    failure_reason: string;
	    fee_cents: number;
	    id: number[];
	    order_id: number[];
	    order_number: number;
	    payment_method: string;
	    payment_status: string;
	    status: string;
	    total_cents: number;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new DeliveryResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.address_snapshot = this.convertValues(source["address_snapshot"], OrderDeliveryAddress);
	        this.change_for_cents = source["change_for_cents"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.customer_name = source["customer_name"];
	        this.customer_phone = source["customer_phone"];
	        this.delivered_at = this.convertValues(source["delivered_at"], null);
	        this.delivery_zone_id = source["delivery_zone_id"];
	        this.dispatched_at = this.convertValues(source["dispatched_at"], null);
	        this.driver_id = source["driver_id"];
	        this.driver_name = source["driver_name"];
	        this.estimated_minutes = source["estimated_minutes"];
	        this.failure_reason = source["failure_reason"];
	        this.fee_cents = source["fee_cents"];
	        this.id = source["id"];
	        this.order_id = source["order_id"];
	        this.order_number = source["order_number"];
	        this.payment_method = source["payment_method"];
	        this.payment_status = source["payment_status"];
	        this.status = source["status"];
	        this.total_cents = source["total_cents"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class DeliveryZoneResponse {
	    active: boolean;
	    cep_end: string;
	    cep_start: string;
	    // Go type: time
	    created_at: any;
	    estimated_minutes: number;
	    fee_cents: number;
	    id: number[];
	    neighborhood: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new DeliveryZoneResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.cep_end = source["cep_end"];
	        this.cep_start = source["cep_start"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.estimated_minutes = source["estimated_minutes"];
	        this.fee_cents = source["fee_cents"];
	        this.id = source["id"];
	        this.neighborhood = source["neighborhood"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class UserResponse {
	    active: boolean;
	    // Go type: time
	    created_at: any;
	    email: string;
	    id: number[];
	    name: string;
	    role: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new UserResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.email = source["email"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class LoginResponse {
	    access_token: string;
	    expires_in: number;
	    refresh_token: string;
	    token_type: string;
	    user: UserResponse;
	
	    static createFrom(source: any = {}) {
	        return new LoginResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.access_token = source["access_token"];
	        this.expires_in = source["expires_in"];
	        this.refresh_token = source["refresh_token"];
	        this.token_type = source["token_type"];
	        this.user = this.convertValues(source["user"], UserResponse);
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
	export class MarginReportItem {
	    cost_cents: number;
	    gross_profit_cents: number;
	    margin_bps: number;
	    margin_percent: string;
	    product_id: number[];
	    product_name: string;
	    product_variant_id: number[];
	    quantity_sold: number;
	    revenue_cents: number;
	    variant_name: string;
	
	    static createFrom(source: any = {}) {
	        return new MarginReportItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cost_cents = source["cost_cents"];
	        this.gross_profit_cents = source["gross_profit_cents"];
	        this.margin_bps = source["margin_bps"];
	        this.margin_percent = source["margin_percent"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity_sold = source["quantity_sold"];
	        this.revenue_cents = source["revenue_cents"];
	        this.variant_name = source["variant_name"];
	    }
	}
	export class ReportPeriod {
	    // Go type: time
	    from: any;
	    timezone: string;
	    // Go type: time
	    to: any;
	
	    static createFrom(source: any = {}) {
	        return new ReportPeriod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = this.convertValues(source["from"], null);
	        this.timezone = source["timezone"];
	        this.to = this.convertValues(source["to"], null);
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
	export class MarginsReportResponse {
	    cost_cents: number;
	    gross_profit_cents: number;
	    items: MarginReportItem[];
	    margin_bps: number;
	    margin_percent: string;
	    period: ReportPeriod;
	    revenue_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new MarginsReportResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cost_cents = source["cost_cents"];
	        this.gross_profit_cents = source["gross_profit_cents"];
	        this.items = this.convertValues(source["items"], MarginReportItem);
	        this.margin_bps = source["margin_bps"];
	        this.margin_percent = source["margin_percent"];
	        this.period = this.convertValues(source["period"], ReportPeriod);
	        this.revenue_cents = source["revenue_cents"];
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
	export class MaterialResponse {
	    active: boolean;
	    available_stock_milli: number;
	    avg_unit_cost_cents: number;
	    avg_unit_cost_micro_cents: number;
	    base_unit: string;
	    // Go type: time
	    created_at: any;
	    current_stock_milli: number;
	    id: number[];
	    low_stock: boolean;
	    min_stock_milli: number;
	    name: string;
	    reserved_stock_milli: number;
	    supplier_id?: number[];
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new MaterialResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.available_stock_milli = source["available_stock_milli"];
	        this.avg_unit_cost_cents = source["avg_unit_cost_cents"];
	        this.avg_unit_cost_micro_cents = source["avg_unit_cost_micro_cents"];
	        this.base_unit = source["base_unit"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.current_stock_milli = source["current_stock_milli"];
	        this.id = source["id"];
	        this.low_stock = source["low_stock"];
	        this.min_stock_milli = source["min_stock_milli"];
	        this.name = source["name"];
	        this.reserved_stock_milli = source["reserved_stock_milli"];
	        this.supplier_id = source["supplier_id"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class OpeningHours {
	    friday: DaySchedule;
	    monday: DaySchedule;
	    saturday: DaySchedule;
	    sunday: DaySchedule;
	    thursday: DaySchedule;
	    tuesday: DaySchedule;
	    wednesday: DaySchedule;
	
	    static createFrom(source: any = {}) {
	        return new OpeningHours(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.friday = this.convertValues(source["friday"], DaySchedule);
	        this.monday = this.convertValues(source["monday"], DaySchedule);
	        this.saturday = this.convertValues(source["saturday"], DaySchedule);
	        this.sunday = this.convertValues(source["sunday"], DaySchedule);
	        this.thursday = this.convertValues(source["thursday"], DaySchedule);
	        this.tuesday = this.convertValues(source["tuesday"], DaySchedule);
	        this.wednesday = this.convertValues(source["wednesday"], DaySchedule);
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
	
	export class OrderDeliverySummary {
	    // Go type: time
	    delivered_at?: any;
	    // Go type: time
	    dispatched_at?: any;
	    driver_id?: number[];
	    estimated_minutes?: number;
	    fee_cents: number;
	    id: number[];
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderDeliverySummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.delivered_at = this.convertValues(source["delivered_at"], null);
	        this.dispatched_at = this.convertValues(source["dispatched_at"], null);
	        this.driver_id = source["driver_id"];
	        this.estimated_minutes = source["estimated_minutes"];
	        this.fee_cents = source["fee_cents"];
	        this.id = source["id"];
	        this.status = source["status"];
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
	export class OrderItemResponse {
	    id: number[];
	    line_total_cents: number;
	    notes: string;
	    price_cents: number;
	    product_id: number[];
	    product_name: string;
	    product_variant_id: number[];
	    quantity: number;
	    service_type: string;
	    unit_cost_snapshot_cents: number;
	    variant_name: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderItemResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.line_total_cents = source["line_total_cents"];
	        this.notes = source["notes"];
	        this.price_cents = source["price_cents"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity = source["quantity"];
	        this.service_type = source["service_type"];
	        this.unit_cost_snapshot_cents = source["unit_cost_snapshot_cents"];
	        this.variant_name = source["variant_name"];
	    }
	}
	export class OrderPaymentSummary {
	    amount_cents?: number;
	    // Go type: time
	    expires_at?: any;
	    id: number[];
	    method?: string;
	    // Go type: time
	    paid_at?: any;
	    provider?: string;
	    qr_code_payload: string;
	    status: string;
	    txid?: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderPaymentSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.amount_cents = source["amount_cents"];
	        this.expires_at = this.convertValues(source["expires_at"], null);
	        this.id = source["id"];
	        this.method = source["method"];
	        this.paid_at = this.convertValues(source["paid_at"], null);
	        this.provider = source["provider"];
	        this.qr_code_payload = source["qr_code_payload"];
	        this.status = source["status"];
	        this.txid = source["txid"];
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
	export class OrderResponse {
	    cancellation_reason: string;
	    // Go type: time
	    cancelled_at?: any;
	    change_for_cents?: number;
	    // Go type: time
	    confirmed_at?: any;
	    // Go type: time
	    created_at: any;
	    created_by?: number[];
	    customer_email: string;
	    customer_id?: number[];
	    customer_name: string;
	    customer_phone: string;
	    delivery?: OrderDeliverySummary;
	    delivery_address?: OrderDeliveryAddress;
	    delivery_fee_cents: number;
	    discount_cents: number;
	    id: number[];
	    items: OrderItemResponse[];
	    low_stock_alerts: StockAlertItem[];
	    notes: string;
	    order_number: number;
	    origin: string;
	    payment?: OrderPaymentSummary;
	    payment_method: string;
	    payment_status: string;
	    public_token: string;
	    // Go type: time
	    reservation_expires_at?: any;
	    // Go type: time
	    scheduled_for?: any;
	    status: string;
	    subtotal_cents: number;
	    total_cents: number;
	    type: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new OrderResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancellation_reason = source["cancellation_reason"];
	        this.cancelled_at = this.convertValues(source["cancelled_at"], null);
	        this.change_for_cents = source["change_for_cents"];
	        this.confirmed_at = this.convertValues(source["confirmed_at"], null);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.created_by = source["created_by"];
	        this.customer_email = source["customer_email"];
	        this.customer_id = source["customer_id"];
	        this.customer_name = source["customer_name"];
	        this.customer_phone = source["customer_phone"];
	        this.delivery = this.convertValues(source["delivery"], OrderDeliverySummary);
	        this.delivery_address = this.convertValues(source["delivery_address"], OrderDeliveryAddress);
	        this.delivery_fee_cents = source["delivery_fee_cents"];
	        this.discount_cents = source["discount_cents"];
	        this.id = source["id"];
	        this.items = this.convertValues(source["items"], OrderItemResponse);
	        this.low_stock_alerts = this.convertValues(source["low_stock_alerts"], StockAlertItem);
	        this.notes = source["notes"];
	        this.order_number = source["order_number"];
	        this.origin = source["origin"];
	        this.payment = this.convertValues(source["payment"], OrderPaymentSummary);
	        this.payment_method = source["payment_method"];
	        this.payment_status = source["payment_status"];
	        this.public_token = source["public_token"];
	        this.reservation_expires_at = this.convertValues(source["reservation_expires_at"], null);
	        this.scheduled_for = this.convertValues(source["scheduled_for"], null);
	        this.status = source["status"];
	        this.subtotal_cents = source["subtotal_cents"];
	        this.total_cents = source["total_cents"];
	        this.type = source["type"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class PaginationMeta {
	    page: number;
	    page_size: number;
	    total_items: number;
	    total_pages: number;
	
	    static createFrom(source: any = {}) {
	        return new PaginationMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.total_items = source["total_items"];
	        this.total_pages = source["total_pages"];
	    }
	}
	export class PaginatedCategoriesResponse {
	    data: CategoryResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedCategoriesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], CategoryResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedCustomersResponse {
	    data: CustomerResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedCustomersResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], CustomerResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedDeliveriesResponse {
	    data: DeliveryResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedDeliveriesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], DeliveryResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedDeliveryZonesResponse {
	    data: DeliveryZoneResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedDeliveryZonesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], DeliveryZoneResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedMaterialsResponse {
	    data: MaterialResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedMaterialsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], MaterialResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedOrdersResponse {
	    data: OrderResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedOrdersResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], OrderResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class ProductionBatchResponse {
	    // Go type: time
	    created_at: any;
	    id: number[];
	    low_stock_alerts: StockAlertItem[];
	    notes: string;
	    produced_by: number[];
	    produced_by_name: string;
	    product_id: number[];
	    product_name: string;
	    product_variant_id: number[];
	    quantity_produced: number;
	    total_material_cost_cents: number;
	    variant_name: string;
	
	    static createFrom(source: any = {}) {
	        return new ProductionBatchResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.id = source["id"];
	        this.low_stock_alerts = this.convertValues(source["low_stock_alerts"], StockAlertItem);
	        this.notes = source["notes"];
	        this.produced_by = source["produced_by"];
	        this.produced_by_name = source["produced_by_name"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity_produced = source["quantity_produced"];
	        this.total_material_cost_cents = source["total_material_cost_cents"];
	        this.variant_name = source["variant_name"];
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
	export class PaginatedProductionBatchesResponse {
	    data: ProductionBatchResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedProductionBatchesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ProductionBatchResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class ProductVariantResponse {
	    active: boolean;
	    available_stock: number;
	    // Go type: time
	    created_at: any;
	    current_stock: number;
	    id: number[];
	    min_stock: number;
	    name: string;
	    price_cents: number;
	    product_id: number[];
	    reserved_stock: number;
	    sku?: string;
	    sort_order: number;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new ProductVariantResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.available_stock = source["available_stock"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.current_stock = source["current_stock"];
	        this.id = source["id"];
	        this.min_stock = source["min_stock"];
	        this.name = source["name"];
	        this.price_cents = source["price_cents"];
	        this.product_id = source["product_id"];
	        this.reserved_stock = source["reserved_stock"];
	        this.sku = source["sku"];
	        this.sort_order = source["sort_order"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class ProductResponse {
	    active: boolean;
	    available_online: boolean;
	    category_id: number[];
	    // Go type: time
	    created_at: any;
	    description: string;
	    featured: boolean;
	    id: number[];
	    image_url?: string;
	    name: string;
	    prep_time_minutes: number;
	    service_type: string;
	    slug: string;
	    sort_order: number;
	    // Go type: time
	    updated_at: any;
	    variants: ProductVariantResponse[];
	
	    static createFrom(source: any = {}) {
	        return new ProductResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.available_online = source["available_online"];
	        this.category_id = source["category_id"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.description = source["description"];
	        this.featured = source["featured"];
	        this.id = source["id"];
	        this.image_url = source["image_url"];
	        this.name = source["name"];
	        this.prep_time_minutes = source["prep_time_minutes"];
	        this.service_type = source["service_type"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
	        this.variants = this.convertValues(source["variants"], ProductVariantResponse);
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
	export class PaginatedProductsResponse {
	    data: ProductResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedProductsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ProductResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class RecipeItemResponse {
	    avg_unit_cost_micro_cents: number;
	    base_unit: string;
	    id: number[];
	    item_cost_cents: number;
	    material_id: number[];
	    material_name: string;
	    quantity_milli: number;
	    sort_order: number;
	
	    static createFrom(source: any = {}) {
	        return new RecipeItemResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.avg_unit_cost_micro_cents = source["avg_unit_cost_micro_cents"];
	        this.base_unit = source["base_unit"];
	        this.id = source["id"];
	        this.item_cost_cents = source["item_cost_cents"];
	        this.material_id = source["material_id"];
	        this.material_name = source["material_name"];
	        this.quantity_milli = source["quantity_milli"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class RecipeResponse {
	    batch_cost_cents: number;
	    // Go type: time
	    created_at: any;
	    estimated_margin_bps: number;
	    estimated_margin_cents: number;
	    id: number[];
	    items: RecipeItemResponse[];
	    notes: string;
	    product_id: number[];
	    product_name: string;
	    product_variant_id: number[];
	    suggested_price_cents?: number;
	    unit_cost_cents: number;
	    // Go type: time
	    updated_at: any;
	    variant_name: string;
	    variant_price_cents: number;
	    yield_units: number;
	
	    static createFrom(source: any = {}) {
	        return new RecipeResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batch_cost_cents = source["batch_cost_cents"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.estimated_margin_bps = source["estimated_margin_bps"];
	        this.estimated_margin_cents = source["estimated_margin_cents"];
	        this.id = source["id"];
	        this.items = this.convertValues(source["items"], RecipeItemResponse);
	        this.notes = source["notes"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.product_variant_id = source["product_variant_id"];
	        this.suggested_price_cents = source["suggested_price_cents"];
	        this.unit_cost_cents = source["unit_cost_cents"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
	        this.variant_name = source["variant_name"];
	        this.variant_price_cents = source["variant_price_cents"];
	        this.yield_units = source["yield_units"];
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
	export class PaginatedRecipesResponse {
	    data: RecipeResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedRecipesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], RecipeResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedStockMovementsResponse {
	    data: StockMovementResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedStockMovementsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StockMovementResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class SupplierResponse {
	    active: boolean;
	    contact_name: string;
	    // Go type: time
	    created_at: any;
	    email: string;
	    id: number[];
	    name: string;
	    notes: string;
	    phone: string;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new SupplierResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.contact_name = source["contact_name"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.email = source["email"];
	        this.id = source["id"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	export class PaginatedSuppliersResponse {
	    data: SupplierResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedSuppliersResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SupplierResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	export class PaginatedUsersResponse {
	    data: UserResponse[];
	    meta: PaginationMeta;
	
	    static createFrom(source: any = {}) {
	        return new PaginatedUsersResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], UserResponse);
	        this.meta = this.convertValues(source["meta"], PaginationMeta);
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
	
	
	
	
	export class RecipeItemInput {
	    material_id: number[];
	    quantity_milli: number;
	    sort_order?: number;
	    unit?: string;
	
	    static createFrom(source: any = {}) {
	        return new RecipeItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.material_id = source["material_id"];
	        this.quantity_milli = source["quantity_milli"];
	        this.sort_order = source["sort_order"];
	        this.unit = source["unit"];
	    }
	}
	
	
	
	export class SalesOriginBreakdown {
	    order_count: number;
	    origin: string;
	    total_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new SalesOriginBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_count = source["order_count"];
	        this.origin = source["origin"];
	        this.total_cents = source["total_cents"];
	    }
	}
	export class SalesPaymentMethodBreakdown {
	    order_count: number;
	    payment_method: string;
	    total_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new SalesPaymentMethodBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_count = source["order_count"];
	        this.payment_method = source["payment_method"];
	        this.total_cents = source["total_cents"];
	    }
	}
	export class SalesTimeSeriesPoint {
	    date: string;
	    order_count: number;
	    revenue_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new SalesTimeSeriesPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.order_count = source["order_count"];
	        this.revenue_cents = source["revenue_cents"];
	    }
	}
	export class SalesReportResponse {
	    avg_ticket_cents: number;
	    by_origin: SalesOriginBreakdown[];
	    by_payment_method: SalesPaymentMethodBreakdown[];
	    cancelled_count: number;
	    cancelled_total_cents: number;
	    delivery_fee_cents: number;
	    discount_cents: number;
	    granularity: string;
	    order_count: number;
	    period: ReportPeriod;
	    series: SalesTimeSeriesPoint[];
	    subtotal_cents: number;
	    total_revenue_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new SalesReportResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.avg_ticket_cents = source["avg_ticket_cents"];
	        this.by_origin = this.convertValues(source["by_origin"], SalesOriginBreakdown);
	        this.by_payment_method = this.convertValues(source["by_payment_method"], SalesPaymentMethodBreakdown);
	        this.cancelled_count = source["cancelled_count"];
	        this.cancelled_total_cents = source["cancelled_total_cents"];
	        this.delivery_fee_cents = source["delivery_fee_cents"];
	        this.discount_cents = source["discount_cents"];
	        this.granularity = source["granularity"];
	        this.order_count = source["order_count"];
	        this.period = this.convertValues(source["period"], ReportPeriod);
	        this.series = this.convertValues(source["series"], SalesTimeSeriesPoint);
	        this.subtotal_cents = source["subtotal_cents"];
	        this.total_revenue_cents = source["total_revenue_cents"];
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
	
	
	export class StockAlertsResponse {
	    materials: StockAlertItem[];
	    variants: StockAlertItem[];
	
	    static createFrom(source: any = {}) {
	        return new StockAlertsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.materials = this.convertValues(source["materials"], StockAlertItem);
	        this.variants = this.convertValues(source["variants"], StockAlertItem);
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
	export class StockMaterialPositionItem {
	    available_milli: number;
	    base_unit: string;
	    current_milli: number;
	    id: number[];
	    low_stock: boolean;
	    min_milli: number;
	    name: string;
	    reserved_milli: number;
	    valuation_cents: number;
	
	    static createFrom(source: any = {}) {
	        return new StockMaterialPositionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available_milli = source["available_milli"];
	        this.base_unit = source["base_unit"];
	        this.current_milli = source["current_milli"];
	        this.id = source["id"];
	        this.low_stock = source["low_stock"];
	        this.min_milli = source["min_milli"];
	        this.name = source["name"];
	        this.reserved_milli = source["reserved_milli"];
	        this.valuation_cents = source["valuation_cents"];
	    }
	}
	
	export class StockVariantPositionItem {
	    available_stock: number;
	    current_stock: number;
	    id: number[];
	    low_stock: boolean;
	    min_stock: number;
	    product_id: number[];
	    product_name: string;
	    reserved_stock: number;
	    variant_name: string;
	
	    static createFrom(source: any = {}) {
	        return new StockVariantPositionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available_stock = source["available_stock"];
	        this.current_stock = source["current_stock"];
	        this.id = source["id"];
	        this.low_stock = source["low_stock"];
	        this.min_stock = source["min_stock"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.reserved_stock = source["reserved_stock"];
	        this.variant_name = source["variant_name"];
	    }
	}
	export class StockReportResponse {
	    loss_cost_cents: number;
	    low_stock_materials_count: number;
	    low_stock_variants_count: number;
	    materials: StockMaterialPositionItem[];
	    period: ReportPeriod;
	    production_batches_count: number;
	    production_material_cost_cents: number;
	    production_units_produced: number;
	    purchase_spend_cents: number;
	    total_active_materials: number;
	    total_active_ready_variants: number;
	    total_material_valuation_cents: number;
	    variants: StockVariantPositionItem[];
	
	    static createFrom(source: any = {}) {
	        return new StockReportResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loss_cost_cents = source["loss_cost_cents"];
	        this.low_stock_materials_count = source["low_stock_materials_count"];
	        this.low_stock_variants_count = source["low_stock_variants_count"];
	        this.materials = this.convertValues(source["materials"], StockMaterialPositionItem);
	        this.period = this.convertValues(source["period"], ReportPeriod);
	        this.production_batches_count = source["production_batches_count"];
	        this.production_material_cost_cents = source["production_material_cost_cents"];
	        this.production_units_produced = source["production_units_produced"];
	        this.purchase_spend_cents = source["purchase_spend_cents"];
	        this.total_active_materials = source["total_active_materials"];
	        this.total_active_ready_variants = source["total_active_ready_variants"];
	        this.total_material_valuation_cents = source["total_material_valuation_cents"];
	        this.variants = this.convertValues(source["variants"], StockVariantPositionItem);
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
	
	export class StoreSettingsResponse {
	    accepted_payment_methods: string[];
	    address_line: string;
	    allow_scheduling: boolean;
	    auto_hide_out_of_stock: boolean;
	    // Go type: time
	    created_at: any;
	    description: string;
	    email: string;
	    id: number[];
	    manual_status: string;
	    opening_hours: OpeningHours;
	    phone: string;
	    pix_reservation_ttl_minutes: number;
	    store_name: string;
	    // Go type: time
	    updated_at: any;
	    whatsapp: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreSettingsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accepted_payment_methods = source["accepted_payment_methods"];
	        this.address_line = source["address_line"];
	        this.allow_scheduling = source["allow_scheduling"];
	        this.auto_hide_out_of_stock = source["auto_hide_out_of_stock"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.description = source["description"];
	        this.email = source["email"];
	        this.id = source["id"];
	        this.manual_status = source["manual_status"];
	        this.opening_hours = this.convertValues(source["opening_hours"], OpeningHours);
	        this.phone = source["phone"];
	        this.pix_reservation_ttl_minutes = source["pix_reservation_ttl_minutes"];
	        this.store_name = source["store_name"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
	        this.whatsapp = source["whatsapp"];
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
	
	export class TopProductReportItem {
	    order_count: number;
	    product_id: number[];
	    product_name: string;
	    product_variant_id: number[];
	    quantity_sold: number;
	    revenue_cents: number;
	    variant_name: string;
	
	    static createFrom(source: any = {}) {
	        return new TopProductReportItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_count = source["order_count"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.product_variant_id = source["product_variant_id"];
	        this.quantity_sold = source["quantity_sold"];
	        this.revenue_cents = source["revenue_cents"];
	        this.variant_name = source["variant_name"];
	    }
	}
	export class TopProductsReportResponse {
	    items: TopProductReportItem[];
	    period: ReportPeriod;
	
	    static createFrom(source: any = {}) {
	        return new TopProductsReportResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], TopProductReportItem);
	        this.period = this.convertValues(source["period"], ReportPeriod);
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
	export class UpdateCategoryRequest {
	    active?: boolean;
	    name?: string;
	    slug?: string;
	    sort_order?: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCategoryRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class UpdateCustomerAddressRequest {
	    city?: string;
	    complement?: string;
	    is_default?: boolean;
	    neighborhood?: string;
	    number?: string;
	    reference?: string;
	    state?: string;
	    street?: string;
	    zip_code?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCustomerAddressRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.city = source["city"];
	        this.complement = source["complement"];
	        this.is_default = source["is_default"];
	        this.neighborhood = source["neighborhood"];
	        this.number = source["number"];
	        this.reference = source["reference"];
	        this.state = source["state"];
	        this.street = source["street"];
	        this.zip_code = source["zip_code"];
	    }
	}
	export class UpdateCustomerRequest {
	    email?: string;
	    name?: string;
	    notes?: string;
	    phone?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCustomerRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	    }
	}
	export class UpdateDeliveryStatusRequest {
	    failure_reason?: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateDeliveryStatusRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.failure_reason = source["failure_reason"];
	        this.status = source["status"];
	    }
	}
	export class UpdateDeliveryZoneRequest {
	    active?: boolean;
	    cep_end?: string;
	    cep_start?: string;
	    estimated_minutes?: number;
	    fee_cents?: number;
	    neighborhood?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateDeliveryZoneRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.cep_end = source["cep_end"];
	        this.cep_start = source["cep_start"];
	        this.estimated_minutes = source["estimated_minutes"];
	        this.fee_cents = source["fee_cents"];
	        this.neighborhood = source["neighborhood"];
	    }
	}
	export class UpdateMaterialRequest {
	    active?: boolean;
	    clear_supplier?: boolean;
	    min_stock_milli?: number;
	    name?: string;
	    supplier_id?: number[];
	    unit?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateMaterialRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.clear_supplier = source["clear_supplier"];
	        this.min_stock_milli = source["min_stock_milli"];
	        this.name = source["name"];
	        this.supplier_id = source["supplier_id"];
	        this.unit = source["unit"];
	    }
	}
	export class UpdateOrderStatusRequest {
	    mark_paid?: boolean;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateOrderStatusRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mark_paid = source["mark_paid"];
	        this.status = source["status"];
	    }
	}
	export class UpdateProductRequest {
	    active?: boolean;
	    available_online?: boolean;
	    category_id?: number[];
	    description?: string;
	    featured?: boolean;
	    name?: string;
	    prep_time_minutes?: number;
	    service_type?: string;
	    slug?: string;
	    sort_order?: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdateProductRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.available_online = source["available_online"];
	        this.category_id = source["category_id"];
	        this.description = source["description"];
	        this.featured = source["featured"];
	        this.name = source["name"];
	        this.prep_time_minutes = source["prep_time_minutes"];
	        this.service_type = source["service_type"];
	        this.slug = source["slug"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class UpdateStoreSettingsRequest {
	    accepted_payment_methods?: string[];
	    address_line?: string;
	    allow_scheduling?: boolean;
	    auto_hide_out_of_stock?: boolean;
	    description?: string;
	    email?: string;
	    manual_status?: string;
	    opening_hours?: OpeningHours;
	    phone?: string;
	    pix_reservation_ttl_minutes?: number;
	    store_name?: string;
	    whatsapp?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateStoreSettingsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accepted_payment_methods = source["accepted_payment_methods"];
	        this.address_line = source["address_line"];
	        this.allow_scheduling = source["allow_scheduling"];
	        this.auto_hide_out_of_stock = source["auto_hide_out_of_stock"];
	        this.description = source["description"];
	        this.email = source["email"];
	        this.manual_status = source["manual_status"];
	        this.opening_hours = this.convertValues(source["opening_hours"], OpeningHours);
	        this.phone = source["phone"];
	        this.pix_reservation_ttl_minutes = source["pix_reservation_ttl_minutes"];
	        this.store_name = source["store_name"];
	        this.whatsapp = source["whatsapp"];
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
	export class UpdateSupplierRequest {
	    active?: boolean;
	    contact_name?: string;
	    email?: string;
	    name?: string;
	    notes?: string;
	    phone?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateSupplierRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.contact_name = source["contact_name"];
	        this.email = source["email"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.phone = source["phone"];
	    }
	}
	export class UpdateUserRequest {
	    active?: boolean;
	    name?: string;
	    password?: string;
	    role?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateUserRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.name = source["name"];
	        this.password = source["password"];
	        this.role = source["role"];
	    }
	}
	export class UpdateVariantRequest {
	    active?: boolean;
	    min_stock?: number;
	    name?: string;
	    price_cents?: number;
	    sku?: string;
	    sort_order?: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdateVariantRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.min_stock = source["min_stock"];
	        this.name = source["name"];
	        this.price_cents = source["price_cents"];
	        this.sku = source["sku"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class UpsertRecipeRequest {
	    items: RecipeItemInput[];
	    notes?: string;
	    yield_units: number;
	
	    static createFrom(source: any = {}) {
	        return new UpsertRecipeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], RecipeItemInput);
	        this.notes = source["notes"];
	        this.yield_units = source["yield_units"];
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

export namespace keyring {
	
	export class PrinterConfig {
	    mode: string;
	    host: string;
	    port: number;
	    paper_width: number;
	    store_name: string;
	
	    static createFrom(source: any = {}) {
	        return new PrinterConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.paper_width = source["paper_width"];
	        this.store_name = source["store_name"];
	    }
	}

}

export namespace main {
	
	export class DeliveryListParams {
	    page?: number;
	    page_size?: number;
	    status?: string;
	    driver_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeliveryListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.status = source["status"];
	        this.driver_id = source["driver_id"];
	    }
	}
	export class MaterialListParams {
	    page?: number;
	    page_size?: number;
	    active?: boolean;
	    supplier_id?: string;
	    low_stock_only?: boolean;
	    search?: string;
	
	    static createFrom(source: any = {}) {
	        return new MaterialListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.active = source["active"];
	        this.supplier_id = source["supplier_id"];
	        this.low_stock_only = source["low_stock_only"];
	        this.search = source["search"];
	    }
	}
	export class OrderListParams {
	    page?: number;
	    page_size?: number;
	    status?: string;
	    origin?: string;
	    payment_method?: string;
	    payment_status?: string;
	    from?: string;
	    to?: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.status = source["status"];
	        this.origin = source["origin"];
	        this.payment_method = source["payment_method"];
	        this.payment_status = source["payment_status"];
	        this.from = source["from"];
	        this.to = source["to"];
	    }
	}
	export class ProductionBatchListParams {
	    page?: number;
	    page_size?: number;
	    product_variant_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProductionBatchListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.product_variant_id = source["product_variant_id"];
	    }
	}
	export class ReportRangeParams {
	    from?: string;
	    to?: string;
	    limit?: number;
	
	    static createFrom(source: any = {}) {
	        return new ReportRangeParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.limit = source["limit"];
	    }
	}
	export class SalesReportParams {
	    from?: string;
	    to?: string;
	    granularity?: string;
	
	    static createFrom(source: any = {}) {
	        return new SalesReportParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.granularity = source["granularity"];
	    }
	}
	export class StockMovementListParams {
	    page?: number;
	    page_size?: number;
	    target_type?: string;
	    target_id?: string;
	    movement_type?: string;
	
	    static createFrom(source: any = {}) {
	        return new StockMovementListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.target_type = source["target_type"];
	        this.target_id = source["target_id"];
	        this.movement_type = source["movement_type"];
	    }
	}
	export class SupplierListParams {
	    page?: number;
	    page_size?: number;
	    active?: boolean;
	    search?: string;
	
	    static createFrom(source: any = {}) {
	        return new SupplierListParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.active = source["active"];
	        this.search = source["search"];
	    }
	}

}

export namespace sse {
	
	export class StatusPayload {
	    status: string;
	    attempt: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new StatusPayload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.attempt = source["attempt"];
	        this.error = source["error"];
	    }
	}

}

